# UpdateHpcShare

更新文件系统冷数据淘汰时间

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --action
    required    string    body    更新文件系统的操作类型。当前仅支持取值 config_gc_time。
  --gc_time
    required    integer    body    文件系统冷数据淘汰时间，单位为小时，取值范围 [1, 100000000]。系统默认为 60 小时
```

## 请求示例

```bash
hcloud SFSTurbo UpdateHpcShare --cli-profile=profileName --project_id=value --share_id=value --action=value --gc_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  gc_time
    integer    文件系统冷数据淘汰时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "gc_time": 10
}
```
### 错误响应示例（HTTP 404）

```json
{
  "errCode": "SFS.TURBO.0002",
  "errMsg": "share not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
