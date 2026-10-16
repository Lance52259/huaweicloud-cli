# ShowIrHistory

查询ir的历史记录

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/irs/{{ir_id}}/histories`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ir_id
    required    string    path    IR的id
  --limit
    optional    integer    query    一次返回的数据,最小1,最大100
  --offset
    optional    integer    query    查询偏移量
```

## 请求示例

```bash
hcloud ProjectMan ShowIrHistory --cli-profile=profileName --ir_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  histories.[N].operation_type
    string    操作类型
  histories.[N].operator.gender
    string    性别
  histories.[N].operator.user_id
    string    用户uuid
  histories.[N].operator.user_name
    string    用户名
  histories.[N].operator.nick_name
    string    昵称
  histories.[N].operator.domain_id
    string    租户uuid
  histories.[N].operator.domain_name
    string    租户名
  histories.[N].details.[N].field_id
    string    操作的字段id
  histories.[N].details.[N].field_label
    string    字段名称
  histories.[N].details.[N].new_value
    string    修改后的值
  histories.[N].details.[N].old_value
    string    修改前的值
  histories.[N].ir_id
    string    历史记录所属IR的id
  histories.[N].created_time
    integer    操作时间
  total
    integer    总数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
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
