# UpdateObsTargetPolicy

更新后端存储自动同步策略

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets/{{target_id}}/policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SFSTurbo UpdateObsTargetPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo UpdateObsTargetPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "policy": {
      "auto_export_policy": {
        "events": [
          {}
        ],
        "prefix": "string",
        "suffix": "string"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SFSTurbo UpdateObsTargetPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
