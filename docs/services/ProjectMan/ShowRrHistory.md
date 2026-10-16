# ShowRrHistory

查询RR的历史记录

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/rrs/{{rr_id}}/histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --rr_id
    required    string    path    RR的id
  --limit
    optional    integer    query    一次返回的数据,最小1,最大100
  --offset
    optional    integer    query    查询偏移量
```

## 请求示例

```bash
hcloud ProjectMan ShowRrHistory --cli-profile=profileName --rr_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  histories.operation_type
    string    操作类型
  histories.operator.user_id
    string    用户uuid
  histories.operator.user_name
    string    用户名
  histories.operator.nick_name
    string    昵称
  histories.operator.domain_id
    string    租户uuid
  histories.operator.domain_name
    string    租户名
  histories.details.[N].field_id
    string    操作的字段id
  histories.details.[N].field_label
    string    字段名称
  histories.details.[N].new_value
    string    修改后的值
  histories.details.[N].old_value
    string    修改前的值
  histories.rr_id
    string    历史记录所属RR的id
  histories.created_time
    integer    变更RR的时间
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": "string",
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
