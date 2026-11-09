# ListSubscriptionTasks

查询运营报表订阅任务。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1/cdn/statistics/subscription-tasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    **参数解释：**
    每页显示的条目数量
    **约束限制：**
    不涉及
    **取值范围：**
    0-100
    **默认取值：**
    5
    > 传入空或0时，会按默认处理
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    > 表示从此偏移量开始查询
    
    **约束限制：**
    不涉及
    **取值范围：**
    offset大于等于0
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud CDN ListSubscriptionTasks/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    订阅任务总数
    **取值范围：**
    不涉及
  data.[N].id
    integer    **参数解释：**
    订阅任务id
    **取值范围：**
    不涉及
  data.[N].create_time
    integer    **参数解释：**
    创建时间
    **取值范围：**
    不涉及
  data.[N].update_time
    integer    **参数解释：**
    最近更新时间
    **取值范围：**
    不涉及
  data.[N].name
    string    **参数解释：**
    订阅任务的名称
    **约束限制：**
    长度不超过32个字符。
    **取值范围：**
    支持大小写字母、中文字符、“-”
  data.[N].period_type
    integer    **参数解释：**
    订阅任务类型
    **取值范围：**
    - 0：日报
    - 1：周报
    - 2：月报
  data.[N].emails
    string    **参数解释：**
    接收运营报表的邮箱地址
    > 支持同时输入多个邮箱地址
    
    **取值范围：**
    多个邮箱地址用英文逗号（,）分隔
  data.[N].domain_name
    string    **参数解释：**
    订阅的域名列表
    > 支持同时输入多个域名
    
    **取值范围：**
    - 多个域名用半角逗号（,）分隔
    - 如果该参数为all，则为账号下的所有域名订阅运营报表
  data.[N].report_type
    string    **参数解释：**
    运营报表类型
    > 支持同时输入多个报表类型
    
    **取值范围：**
    - 多个报表类型以英文逗号（,）分隔
    - 0：访问区域分布
    - 1：国家分布
    - 2：运营商分布
    - 3：域名排行（按流量排序）
    - 4：热门URL（按流量排序）
    - 5：热门URL（按请求数排序）
    - 6：热门Referer（按流量排序）
    - 7：热门Referer（按请求数排序）
    - 10：回源热门URL（按流量排序）
    - 11：回源热门URL（按请求数排序）
    - 13：热门UA（按流量排序）
    - 14：热门UA（按请求数排序）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "create_time": 1675134803874,
      "domain_name": "www.test1.com",
      "emails": "a****@email.com",
      "id": 101,
      "name": "CDN日报",
      "period_type": 0,
      "report_type": "0",
      "update_time": 1675134803874
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
