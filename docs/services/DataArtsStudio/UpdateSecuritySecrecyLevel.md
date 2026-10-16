# UpdateSecuritySecrecyLevel

根据指定的id修改密级

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/security/data-classification/secrecy-level/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --id
    required    string    path    密级id
  --description
    optional    string    body    密级描述
```

## 请求示例

```bash
hcloud DataArtsStudio UpdateSecuritySecrecyLevel --cli-profile=profileName --project_id=value --workspace=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  secrecy_level_id
    string    密级id
  secrecy_level_name
    string    密级名称
  secrecy_level_number
    integer    密级等级
  description
    string    密级描述
  created_by
    string    创建者
  created_at
    integer    创建时间
  updated_by
    string    更新者
  updated_at
    integer    更新时间
  instance_id
    string    DataArts实例ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": 1668998595733,
  "created_by": "ei_dayu_xxxxxx_01",
  "description": "test modify the secrecy level",
  "instance_id": "ff1b509366614b23a51866233c696501",
  "secrecy_level_id": "8a948095841c87e90184980d01a20000",
  "secrecy_level_name": "test_secrecy_level",
  "secrecy_level_number": 1,
  "updated_at": 1709558070704,
  "updated_by": "ei_dayu_xxxxxx_01"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
