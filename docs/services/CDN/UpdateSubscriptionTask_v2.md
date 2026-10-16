# UpdateSubscriptionTask

修改运营报表订阅任务。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`PUT /v1/cdn/statistics/subscription-tasks/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    integer    path    **参数解释：**
    订阅任务id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --domain_name
    optional    string    body    **参数解释：**
    订阅的域名列表
    > 支持同时输入多个域名
    
    **约束限制：**
    不涉及
    **取值范围：**
    - 多个域名用半角逗号（,）分隔
    - 如果该参数为all，则为账号下的所有域名订阅运营报表
    **默认取值：**
    不涉及
  --emails
    optional    string    body    **参数解释：**
    接收运营报表的邮箱地址
    > 支持同时输入多个邮箱地址
    
    **约束限制：**
    不涉及
    **取值范围：**
    多个邮箱地址用英文逗号（,）分隔
    **默认取值：**
    不涉及
  --name
    optional    string    body    **参数解释：**
    订阅任务的名称
    **约束限制：**
    长度不超过32个字符
    **取值范围：**
    支持大小写字母、中文字符、“-”
    **默认取值：**
    不涉及
  --period_type
    optional    integer    body    **参数解释：**
    订阅任务类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 0：日报
    - 1：周报
    - 2：月报
    **默认取值：**
    不涉及
  --report_type
    optional    string    body    **参数解释：**
    运营报表类型
    > 支持同时输入多个报表类型
    
    **约束限制：**
    不涉及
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

## 请求示例

1. 执行 `hcloud CDN UpdateSubscriptionTask/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateSubscriptionTask/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain_name": "value",
    "emails": "value",
    "name": "value",
    "period_type": 1,
    "report_type": "value"
  },
  "path": {
    "id": 1
  }
}
```

```bash
hcloud CDN UpdateSubscriptionTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP default）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
