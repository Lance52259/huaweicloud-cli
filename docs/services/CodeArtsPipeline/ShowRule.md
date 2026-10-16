# ShowRule

获取单条规则详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v2/{{domain_id}}/rules/{{rule_id}}/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --rule_id
    required    string    path    规则ID
  --cloud_project_id
    optional    string    query    项目ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowRule --cli-profile=profileName --domain_id=value --rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": [
    {
      "can_modify_when_inherit": true,
      "group_name": "MavenUnitTest",
      "properties": [
        {
          "key": "build.PassRatio",
          "name": "PassRatio",
          "operator": "=",
          "type": "judge",
          "value": "0.1",
          "value_type": "float"
        },
        {
          "key": "build.TotalCases",
          "name": "TotalCases",
          "operator": "=",
          "type": "judge",
          "value": "0.1",
          "value_type": "float"
        },
        {
          "key": "build.CoverageRatio",
          "name": "CoverageRatio",
          "operator": "=",
          "type": "judge",
          "value": "0.1",
          "value_type": "float"
        }
      ]
    }
  ],
  "create_time": "2023-10-20T10:30:20",
  "creator": "847a5317086c41798469d0868535943a",
  "id": "865b4c2d616b46ab890fff056a6f7e05",
  "name": "新建规则-20231020103003",
  "plugin_id": "official_devcloud_cloudBuild",
  "plugin_name": "official_devcloud_cloudBuild",
  "plugin_version": "0.0.15",
  "type": "Build",
  "update_time": "2023-10-20T10:30:20",
  "updater": "847a5317086c41798469d0868535943a",
  "version": "e2db2a63b3064252874b1b5a8571e2be"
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
