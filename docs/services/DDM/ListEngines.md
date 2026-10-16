# ListEngines

查询DDM引擎信息详情。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/engines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    分页参数：每页多少条 [大于0且小于等于128]。默认值是128。
  --offset
    optional    integer    query    分页参数：起始值 [大于等于0] 。默认值是0。
```

## 请求示例

```bash
hcloud DDM ListEngines --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  engineGroups.[N].id
    string    引擎id。
  engineGroups.[N].name
    string    引擎名称。
  engineGroups.[N].version
    string    引擎版本。
  engineGroups.[N].supportAzs.[N].code
    string    可用区编码。
  engineGroups.[N].supportAzs.[N].name
    string    可用区名称。
  engineGroups.[N].supportAzs.[N].favored
    boolean    是否支持。
  offset
    integer    分页参数: 起始值。
  limit
    integer    分页参数：每页多少条。
  total
    integer    引擎信息总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "engineGroups": [
    {
      "id": "b6907aa2-aacb-3ac9-9782-b90b152d456c",
      "name": "ddm",
      "supportAzs": [
        {
          "code": "az1xahz",
          "favored": false,
          "name": "az1xahz"
        },
        {
          "code": "az2xahz",
          "favored": true,
          "name": "az2xahz"
        }
      ],
      "version": "3.0.8"
    }
  ],
  "limit": 128,
  "offset": 0,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
