package service

import (
	"fmt"
	"testing"

	_ "github.com/aichy126/igo/db"
	"github.com/aichy126/knockbox/internal/models"
)

// 增量同步的游标语义：out.Rev 是客户端下次该带回来的 since。
//
// 没取完时它必须停在「本页最后一条」，不能跳到全局水位线——
// 跳过去的话下一次请求会从水位线开始，中间那一段永远拉不到了。
func TestSinceCursorStopsAtLastRowWhenTruncated(t *testing.T) {
	d, _ := newTestDAO(t)
	uid := mustUser(t, d)
	ch, err := NewChannel(d).Create(uid, ChannelInput{})
	if err != nil {
		t.Fatal(err)
	}
	s := NewSend(d)
	for i := 0; i < 5; i++ {
		if _, err := s.Deliver(ch, SendInput{Body: "m"}, ""); err != nil {
			t.Fatal(err)
		}
	}

	sync := NewSync(d)
	page, err := sync.Since(uid, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 2 {
		t.Fatalf("limit=2 应当回 2 条，得到 %d", len(page.Messages))
	}
	if !page.HasMore {
		t.Fatal("还有 3 条没取，has_more 应当为真")
	}
	last := page.Messages[len(page.Messages)-1].Rev
	if page.Rev != last {
		t.Fatalf("没取完时游标应当停在本页最后一条 rev=%d，得到 %d", last, page.Rev)
	}

	// 用它继续拉，一条都不能漏
	seen := len(page.Messages)
	cursor := page.Rev
	for i := 0; i < 5 && seen < 5; i++ {
		page, err = sync.Since(uid, cursor, 2)
		if err != nil {
			t.Fatal(err)
		}
		seen += len(page.Messages)
		cursor = page.Rev
	}
	if seen != 5 {
		t.Fatalf("按游标翻完应当拿到 5 条，实际 %d 条", seen)
	}
	if page.HasMore {
		t.Error("翻完之后 has_more 应当为假")
	}
}

// 取完时游标是全局水位线，这样删除、已读这些改动也不会被漏掉。
func TestSinceCursorIsWatermarkWhenDrained(t *testing.T) {
	d, _ := newTestDAO(t)
	uid := mustUser(t, d)
	ch, err := NewChannel(d).Create(uid, ChannelInput{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewSend(d).Deliver(ch, SendInput{Body: "m"}, ""); err != nil {
		t.Fatal(err)
	}
	cur, err := d.CurrentRev()
	if err != nil {
		t.Fatal(err)
	}
	page, err := NewSync(d).Since(uid, 0, 200)
	if err != nil {
		t.Fatal(err)
	}
	if page.HasMore {
		t.Fatal("只有一条，不该还有更多")
	}
	if page.Rev != cur {
		t.Errorf("取完时游标应当是全局水位线 %d，得到 %d", cur, page.Rev)
	}
}

// 删除要以墓碑的形式出现在同步流里，而且不带任何内容。
func TestSinceCarriesDeletionAsEmptyTombstone(t *testing.T) {
	d, _ := newTestDAO(t)
	uid := mustUser(t, d)
	ch, err := NewChannel(d).Create(uid, ChannelInput{})
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewSend(d).Deliver(ch, SendInput{Title: "秘密", Body: "正文"}, "")
	if err != nil {
		t.Fatal(err)
	}
	sync := NewSync(d)
	first, err := sync.Since(uid, 0, 200)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sync.Delete(uid, []string{m.UID}); err != nil {
		t.Fatal(err)
	}

	page, err := sync.Since(uid, first.Rev, 200)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Messages) != 1 {
		t.Fatalf("删除应当作为一条变更出现，得到 %d 条", len(page.Messages))
	}
	v := page.Messages[0]
	if !v.Deleted {
		t.Error("没有标记为已删除")
	}
	if v.Title != "" || v.Body != "" || v.Summary != "" || v.Extra != "" {
		t.Errorf("墓碑不该带任何内容：%+v", v)
	}
}

// 客户端的 since 比 GC 水位线还旧，说明它缺的那块永远补不回来，必须全量重载。
func TestSinceResetsWhenBehindGCWatermark(t *testing.T) {
	d, _ := newTestDAO(t)
	uid := mustUser(t, d)
	if err := d.KVSet(models.KVGCWatermark, "100", 0); err != nil {
		t.Fatal(err)
	}
	page, err := NewSync(d).Since(uid, 50, 200)
	if err != nil {
		t.Fatal(err)
	}
	if !page.Reset {
		t.Error("since 落在水位线之前，应当要求客户端全量重载")
	}

	page, err = NewSync(d).Since(uid, 150, 200)
	if err != nil {
		t.Fatal(err)
	}
	if page.Reset {
		t.Error("since 在水位线之后，不该要求重载")
	}
}

// 新设备从 0 开始全量同步、而 GC 水位线落在第一页之后时，必须能翻到底。
//
// 第一页的游标停在本页最后一条；如果它仍低于水位线，下一次请求就会被当成
// 「离线太久的老设备」要求重载、退回第一页，客户端拿到的永远是同一页。
// 这里照客户端的做法翻页（reset 只是提示，游标照样取 page.Rev），
// 断言能在有限次数内拿到全部消息并停下来。
func TestFullLoadPagesPastGCWatermark(t *testing.T) {
	d, _ := newTestDAO(t)
	uid := mustUser(t, d)
	ch, err := NewChannel(d).Create(uid, ChannelInput{})
	if err != nil {
		t.Fatal(err)
	}
	const total = 10
	s := NewSend(d)
	for i := 0; i < total; i++ {
		if _, err := s.Deliver(ch, SendInput{Body: "m"}, ""); err != nil {
			t.Fatal(err)
		}
	}
	// 水位线落在第 7 条附近：limit=3 时第一页、第二页的游标都在它之前
	cur, err := d.CurrentRev()
	if err != nil {
		t.Fatal(err)
	}
	if err := d.KVSet(models.KVGCWatermark, fmt.Sprint(cur-3), 0); err != nil {
		t.Fatal(err)
	}

	sync := NewSync(d)
	seen := map[string]bool{}
	cursor := int64(0)
	for i := 0; ; i++ {
		if i >= total {
			t.Fatalf("翻了 %d 页还没结束，只拿到 %d 条——游标卡在水位线之前反复重载", i, len(seen))
		}
		page, err := sync.Since(uid, cursor, 3)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range page.Messages {
			seen[m.UID] = true
		}
		cursor = page.Rev
		if !page.HasMore {
			break
		}
	}
	if len(seen) != total {
		t.Fatalf("全量同步应当拿到 %d 条，实际 %d 条", total, len(seen))
	}

	// 翻完之后再同步一次，不该再被要求重载
	page, err := sync.Since(uid, cursor, 3)
	if err != nil {
		t.Fatal(err)
	}
	if page.Reset {
		t.Error("全量同步完成后游标仍低于水位线，下一次同步又会重载")
	}
}
