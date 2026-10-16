# UpdateObsTargetPolicy

更新后端存储自动同步策略

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets/{{target_id}}/policy`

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
  --policy.auto_export_policy.events.[N]
    optional    array<string>    body    后端存储自动导出到OBS桶的数据更新类型。
  --policy.auto_export_policy.prefix
    optional    string    body    后端存储内对象匹配前缀
  --policy.auto_export_policy.suffix
    optional    string    body    后端存储内对象匹配后缀
```

## 请求示例

1. 执行 `hcloud SFSTurbo UpdateObsTargetPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo UpdateObsTargetPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy": {
      "auto_export_policy": {
        "events": [
          {}
        ],
        "prefix": "value",
        "suffix": "value"
      }
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value",
    "target_id": "value"
  }
}
```

```bash
hcloud SFSTurbo UpdateObsTargetPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  target_id
    string    绑定关系ID
  policy.auto_export_policy.events.[N]
    array<string>    后端存储自动导出到OBS桶的数据更新类型。
  policy.auto_export_policy.prefix
    string    后端存储内对象匹配前缀
  policy.auto_export_policy.suffix
    string    后端存储内对象匹配后缀
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy": {
    "auto_export_policy": {
      "events": [
        "NEW",
        "CHANGED",
        "DELETED"
      ]
    }
  },
  "target_id": "xxxxxx-xxx-xxxx-xxxxxxx"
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
