# SetHpcCacheBackend

配置hpc缓存型后端信息

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST 04 /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --update_hpc_cache.action
    required    string    body    配置hpc缓存型的动作，如initialize_overlay
  --update_hpc_cache.data.ck_time
    required    integer    body    后端校验时间。单位：秒。指定时间间隔进行线上缓存文件与后端存储文件比较，存在变化则自动更新。0表示文件进行实时校验。
  --update_hpc_cache.data.gc_time
    required    integer    body    冷数据淘汰时间。单位：小时。指定时间内线上缓存的数据如果没有被访问则会自动从缓存中删除。0表示数据不会因为时间原因自动从缓存中删除。
  --update_hpc_cache.data.nas.[N].name
    optional    string    body    nas 配置名
  --update_hpc_cache.data.nas.[N].type
    optional    string    body    nas 配置协议类型
  --update_hpc_cache.data.nas.[N].url
    optional    string    body    nas 配置 ip
```

## 请求示例

1. 执行 `hcloud SFSTurbo SetHpcCacheBackend --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo SetHpcCacheBackend --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "update_hpc_cache": {
      "action": "value",
      "data": {
        "ck_time": 1,
        "gc_time": 1,
        "nas": [
          {
            "name": "value",
            "type": "value",
            "url": "value"
          }
        ]
      }
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo SetHpcCacheBackend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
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
