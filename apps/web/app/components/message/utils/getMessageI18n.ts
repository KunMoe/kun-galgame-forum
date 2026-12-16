import type { Notification, NotificationType } from '#shared/utils/api/schemas'

const messageTemplates: Record<NotificationType, string> = {
  upvoted: ' 推了您!',
  liked: ' 点赞了您!',
  favorited: ' 收藏了您!',
  replied: ' 回复了您!',
  commented: ' 评论了您!',
  mentioned: ' 提到了您！',
  followed_thread_activity: ' 在您关注的评论区发表了新评论',
  best_answer_chosen: '您的回复被标记为最佳答案!',
  reply_pinned: ' 置顶了您的回复!',
  quiz_answered: ' 回答了您的题目!',
  resource_link_reported: ' 报告了您的资源链接已过期！',
  edit_requested: ' 向您提出更新请求！',
  edit_merged: ' 合并了您的更新请求！',
  edit_declined: ' 拒绝了您的更新请求！',
  lottery_won: ' 的抽奖开奖了, 您中奖了!',
  lottery_drawn: ' 的抽奖开奖了',
  lottery_code_expired: ' 的抽奖兑换码已过领取期限',
  lottery_prizes_returned: '抽奖奖品退回通知',
  poll_closed: ' 的投票已经截止',
  poll_option_removed: ' 删除了您投票的选项',
  user_followed: ' 关注了您!',
  followee_topic_created: ' 发布了新话题!',
  followee_activity_published: ' 发布了新内容!',
  subscribed_topic_replied: ' 在您关注的话题中发表了新回复',
  resource_relocated: ' 通知您: 资源已搬迁到 一起萌·LetMoe',
  resource_removed: '您发布的资源已被删除',
  system_notice: '系统通知'
}

export const getMessageI18n = (notification: Notification) => {
  if (
    notification.notification_type === 'mentioned' &&
    notification.excerpt_markdown.trim() &&
    notification.origin === 'local'
  ) {
    return messageTemplates.replied
  }
  if (notification.actor_count > 1) {
    if (notification.notification_type === 'liked') {
      return ` 等 ${notification.actor_count} 人点赞了您!`
    }
    if (notification.notification_type === 'followed_thread_activity') {
      return ` 等 ${notification.actor_count} 人在您关注的评论区发表了 ${notification.item_count} 条新评论`
    }
    if (notification.notification_type === 'user_followed') {
      return ` 等 ${notification.actor_count} 人关注了您!`
    }
    if (notification.notification_type === 'subscribed_topic_replied') {
      return ` 等 ${notification.actor_count} 人在您关注的话题中发表了 ${notification.item_count} 条新回复`
    }
  }
  if (
    notification.notification_type === 'system_notice' &&
    notification.item_count > 1
  ) {
    return `系统通知 (${notification.item_count} 条)`
  }
  if (
    notification.notification_type === 'followee_activity_published' &&
    notification.item_count > 1
  ) {
    const count =
      notification.item_count >= 100 ? '100+' : notification.item_count
    return ` 发布了 ${count} 个新内容`
  }
  if (
    notification.notification_type === 'followed_thread_activity' &&
    notification.item_count > 1
  ) {
    return ` 在您关注的评论区发表了 ${notification.item_count} 条新评论`
  }
  if (
    notification.notification_type === 'subscribed_topic_replied' &&
    notification.item_count > 1
  ) {
    return ` 在您关注的话题中发表了 ${notification.item_count} 条新回复`
  }
  return messageTemplates[notification.notification_type]
}
