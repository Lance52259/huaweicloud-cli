# ShowProjectStrategy

查询项目级策略详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/rule-sets/{{rule_set_id}}/gray/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --rule_set_id
    required    string    path    策略ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowProjectStrategy --cli-profile=profileName --project_id=value --rule_set_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2022-11-14T16:12:12",
  "creator": "system",
  "id": "f9228e23118c4fa5a9c86493ea0cffc2",
  "is_valid": true,
  "name": "系统策略",
  "rule_instances": [
    {
      "content": [
        {
          "can_modify_when_inherit": true,
          "group_name": "API测试通过率门禁",
          "properties": [
            {
              "key": "apitest",
              "name": "api测试通过率",
              "operator": "\u003e=",
              "type": "judge",
              "value": "1.0",
              "value_type": "float"
            }
          ]
        }
      ],
      "id": "ee207826d1773f9122857474af314e48",
      "is_valid": false,
      "name": "API测试通过率门禁",
      "plugin_id": "official_devcloud_apiTest",
      "plugin_name": "official_devcloud_apiTest",
      "plugin_version": "0.0.1",
      "type": "Gate",
      "version": "90cd646fa8cd7f91d38e592dbb76a62e"
    }
  ],
  "update_time": "2023-03-13T20:40:56",
  "updater": "system",
  "version": "ace33a17a73442e398fedc123d047da2"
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
