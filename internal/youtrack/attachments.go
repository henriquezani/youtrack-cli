package youtrack

import (
	"context"
	"net/url"
)

// IssueAttachments lista os anexos de uma issue — os do corpo e os dos comentários,
// que o endpoint /issues/<ID>/attachments devolve juntos.
//
//	anexos, err := c.IssueAttachments(ctx, "SMP-2517")
func (c *Client) IssueAttachments(ctx context.Context, id string) ([]Attachment, error) {
	id, err := requireIssueID(id)
	if err != nil {
		return nil, err
	}

	var anexos []Attachment
	values := url.Values{"fields": {"name,size,mimeType,url"}}
	err = c.do(ctx, "GET", "/issues/"+url.PathEscape(id)+"/attachments", values, nil, &anexos)
	return anexos, err
}
