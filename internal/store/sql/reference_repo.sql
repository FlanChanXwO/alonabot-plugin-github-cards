-- 在同一个读快照内决定默认仓库和唯一订阅回退，避免两次查询间出现状态变化。
SELECT COALESCE(
   (SELECT repo FROM chat_settings WHERE instance=? AND session=?),
   (SELECT MIN(repo) FROM subscriptions WHERE instance=? AND session=? HAVING COUNT(DISTINCT repo)=1),'')
