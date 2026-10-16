# ShowStrategy

获取策略详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/tenant/rule-sets/{{rule_set_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --rule_set_id
    required    string    path    策略ID
  --cloud_project_id
    optional    string    query    项目ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowStrategy --cli-profile=profileName --domain_id=value --rule_set_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2023-09-25T19:32:14",
  "creator": "847a5317086c41798469d0868535943a",
  "id": "6cb18ee5ca1c48caa335706e0e5ee288",
  "is_valid": true,
  "name": "创建一个租户级策略",
  "rule_instances": [
    {
      "content": [
        {
          "can_modify_when_inherit": false,
          "group_name": "API测试通过率门禁",
          "properties": [
            {
              "key": "apitest",
              "name": "api测试通过率",
              "operator": "\u003e=",
              "type": "judge",
              "value": "0.5",
              "value_type": "float"
            }
          ]
        }
      ],
      "id": "80cfcff078074b8aa7951d7b67b3137b",
      "is_valid": true,
      "name": "api自动化创建规则dyEnd",
      "plugin_id": "official_devcloud_apiTest",
      "plugin_name": "official_devcloud_apiTest",
      "plugin_version": "0.0.6",
      "type": "Gate",
      "version": "8128ca663cdc4cea9a6dc05e53ae0a55"
    }
  ],
  "update_time": "2023-10-20T17:12:41",
  "updater": "847a5317086c41798469d0868535943a",
  "version": "c0ca09cfda8a426bbdb8df4c34c4831e"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
