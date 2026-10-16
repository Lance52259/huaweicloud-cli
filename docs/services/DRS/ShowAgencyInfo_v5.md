# ShowAgencyInfo

查询委托权限详情

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/agency/{{agency_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --agency_name
    required    string    path    委托名称。
```

## 请求示例

```bash
hcloud DRS ShowAgencyInfo/v5 --cli-profile=profileName --project_id=value --agency_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_existed
    boolean    委托是否存在。
  name
    string    委托名称。
  roles.[N].name
    string    策略名称。
  roles.[N].description
    string    策略描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_existed": true,
  "name": "DRS_AGENTCY",
  "roles": [
    {
      "description": "策略描述1",
      "name": "DRS FullAccess"
    },
    {
      "description": "策略描述2",
      "name": "Tenant Administrator"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.00000000",
  "error_msg": "Success"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DRS.00000000",
  "error_msg": "Success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
