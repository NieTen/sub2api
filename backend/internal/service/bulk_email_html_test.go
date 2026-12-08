package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBulkEmailHTMLPreservesFormattingAndRemovesUnsafeContent(t *testing.T) {
	source := `<div style="padding:24px;background-color:#eff6ff;position:fixed;background-image:url(https://tracker.example)"><h2>公告</h2><p><strong>重点</strong>内容<script>alert(1)</script><img src="https://tracker.example" onerror="alert(1)"></p><a href="javascript:alert(1)">危险链接</a><a href="https://example.com" onclick="alert(1)">安全链接</a><svg><text>隐藏内容</text></svg></div>`
	body, text, err := sanitizeBulkEmailHTML(source)
	require.NoError(t, err)
	require.Contains(t, body, `<h2>公告</h2>`)
	require.Contains(t, body, `<strong>重点</strong>`)
	require.Contains(t, body, `style="padding:24px;background-color:#eff6ff"`)
	require.Contains(t, body, `href="https://example.com"`)
	for _, forbidden := range []string{"script", "onclick", "onerror", "position", "tracker.example", "javascript", "svg", "隐藏内容"} {
		require.NotContains(t, body, forbidden)
	}
	require.Contains(t, text, "重点内容")
	rendered := bulkEmailHTML(&BulkEmailBatch{Body: body, BodyFormat: "html", Images: []EmailInlineImage{{FileName: "图.png"}}})
	require.Contains(t, rendered, `<strong>重点</strong>`)
	require.Contains(t, rendered, `src="cid:image-0"`)
	require.NotContains(t, rendered, "&lt;strong&gt;")
	// 旧批次继续按纯文本显示，不会把正文里的标签当成 HTML。
	require.Contains(t, bulkEmailHTML(&BulkEmailBatch{Body: `<strong>旧正文</strong>`}), "&lt;strong&gt;")
}

func TestBulkEmailCreateRichTextRejectsEmptyAndStoresSanitizedBody(t *testing.T) {
	settings := newNotificationEmailMemorySettingRepo()
	require.NoError(t, settings.Set(context.Background(), SettingKeySMTPHost, "smtp.example.com"))
	repo := &bulkEmailTestRepository{}
	svc := NewBulkEmailService(repo, NewEmailService(settings, nil), nil)
	for _, body := range []string{`<p><br></p>`, `<p>&nbsp;</p>`, `<script>内容</script>`, `<img src=x>`} {
		_, err := svc.Create(context.Background(), 8, BulkEmailCreateInput{Subject: "通知", Body: body, BodyFormat: "html", AllActive: true})
		require.ErrorIs(t, err, ErrBulkEmailInvalid)
	}
	batch, err := svc.Create(context.Background(), 8, BulkEmailCreateInput{Subject: "通知", Body: `<p onclick="evil()"><b>正文</b></p>`, BodyFormat: "html", AllActive: true})
	require.NoError(t, err)
	require.Equal(t, "html", batch.BodyFormat)
	require.Equal(t, `<p><b>正文</b></p>`, batch.Body)
}

func TestBulkEmailConditionsTakePriorityOverManualSelection(t *testing.T) {
	settings := newNotificationEmailMemorySettingRepo()
	require.NoError(t, settings.Set(context.Background(), SettingKeySMTPHost, "smtp.example.com"))
	for _, ids := range [][]int64{nil, {2, 3}} {
		repo := &bulkEmailTestRepository{}
		svc := NewBulkEmailService(repo, NewEmailService(settings, nil), nil)
		_, err := svc.Create(context.Background(), 8, BulkEmailCreateInput{Subject: "通知", Body: "正文", UserIDs: ids, RecipientFilter: BulkEmailRecipientFilter{BalanceCondition: BulkEmailBalancePositive}})
		require.NoError(t, err)
		require.True(t, repo.allActive)
		require.Empty(t, repo.userIDs)
	}
	repo := &bulkEmailTestRepository{}
	svc := NewBulkEmailService(repo, NewEmailService(settings, nil), nil)
	_, err := svc.Create(context.Background(), 8, BulkEmailCreateInput{Subject: "通知", Body: "正文", UserIDs: []int64{2, 3}})
	require.NoError(t, err)
	require.False(t, repo.allActive)
	require.Equal(t, []int64{2, 3}, repo.userIDs)
	_, err = svc.Create(context.Background(), 8, BulkEmailCreateInput{Subject: "通知", Body: "正文"})
	require.ErrorIs(t, err, ErrBulkEmailInvalid)
}
