package notification

import (
	"context"
	"errors"

	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/FlanChanXwO/alonabot-plugin-github-cards/internal/store"
)

// notify 检查当前目标的去重记录，未投递过时发送通知并记录结果。
// 发送成功或虽报错但包含有效回执时，均尝试记录投递；无有效回执的发送错误不写入历史。
//
// 参数：
//   - ctx：控制去重查询与消息发送；发送后的记账不随其取消。
//   - to：目标实例和会话，用于限定去重记录并寻址消息。
//   - id：目标会话内用于去重的通知标识。
//   - text：本次要发送的纯文本通知。
//
// 通知已记录或本次发送、记账均成功时返回 nil；查询、发送或记账失败时返回相应错误，发送与记账同时失败则合并两者。
func (h *dispatcher) notify(ctx context.Context, to store.Target, id, text string) error {
	sent, err := h.services.Store.Delivered(ctx, to, id)
	if err != nil || sent {
		return err
	}
	receipt, err := send.Send(ctx, to.Session, message.Text(text))
	if err != nil && (receipt == nil || receipt.Ref() == "") {
		return err
	}
	return errors.Join(err, h.services.Store.RecordDelivery(context.WithoutCancel(ctx), to, id))
}
