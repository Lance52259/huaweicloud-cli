# ListSubscriptionTasks

查询运营报表订阅任务。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1/cdn/statistics/subscription-tasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
