package notification

import (
	"grpc_auth/internal/domain/notification"
)

type Adapter interface {
	Send(email string, body string) error
}

type TemplateRenderer interface {
	RenderRestorePassword(data any) (string, error)
}

type NotificationCLIDispatcher struct {
	adapter Adapter
	tpl     TemplateRenderer
}

func NewNotificationCLIDispatcher(adapter Adapter, tpl TemplateRenderer) *NotificationCLIDispatcher {
	return &NotificationCLIDispatcher{
		adapter: adapter,
		tpl:     tpl,
	}
}

func (n NotificationCLIDispatcher) SendRestorePassword(user notification.PasswordChange) error {
	body, err := n.tpl.RenderRestorePassword(user)
	if err != nil {
		return err
	}

	n.adapter.Send(user.Email.String(), body)

	return nil
}
