# DeleteBackendTarget

删除后端存储

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets/{{target_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --target_id
    required    string    path    绑定关系ID
  --delete_data_in_file_system
    optional    boolean    query    删除后端存储时是否同时删除文件系统内的联动目录及其数据文件，默认为 false。数据删除后无法恢复，请谨慎操作。
```

## 请求示例

```bash
hcloud SFSTurbo DeleteBackendTarget --cli-profile=profileName --project_id=value --share_id=value --target_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  target_id
    string    绑定关系ID
  delete_data_in_file_system
    boolean    删除后端存储时是否同时删除文件系统内的联动目录及其数据文件
  lifecycle
    string    绑定状态。只支持DELETING和FAILED
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "delete_data_in_file_system": false,
  "life_cycle": "DELETING",
  "target_id": "00000334-xxxx-402d-a5d4-bxxxxx87b939"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "errCode": "SFS.TURBO.0126",
  "errMsg": "target not found, not bound yet"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
