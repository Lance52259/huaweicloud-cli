# UpdateFsDirQuota

更新目标文件夹配额

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/dir-quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --path
    required    string    body    合法的已存在的目录的全路径
  --capacity
    optional    integer    body    目录的容量大小，单位：MB; 不填写则默认为0; 设置为0会导致数据无法写入目录; capacity和quota至少二选一
  --inode
    optional    integer    body    目录的inode数量限制; 不填写则默认为0; 设置为0会导致数据无法写入目录; capacity和quota至少二选一
```

## 请求示例

1. 执行 `hcloud SFSTurbo UpdateFsDirQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo UpdateFsDirQuota --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "capacity": 1,
    "inode": 1,
    "path": "value"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo UpdateFsDirQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  path
    string    合法的已存在的目录的全路径
  capacity
    integer    目录的容量大小，单位：MB
  inode
    integer    目录的inode数量限制
  used_capacity
    integer    目录已使用的容量大小，单位：MB。仅SFSTurbo 20MB/s/TiB、40MB/s/TiB、125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/s/TiB返回该字段
  used_inode
    integer    目录的已使用的inode数量。仅SFSTurbo 20MB/s/TiB、40MB/s/TiB、125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/s/TiB返回该字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacity": 1024,
  "inode": 100000,
  "path": "/data/test"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0102",
  "errMsg": "Path is not directory"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "errCode": "SFS.TURBO.0113",
  "errMsg": "dir not create quota"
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
