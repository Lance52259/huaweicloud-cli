# UpdateFsDirQuota

更新目标文件夹配额

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/fs/dir-quota`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud SFSTurbo UpdateFsDirQuota --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo UpdateFsDirQuota --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "capacity": 0,
    "inode": 0,
    "path": "string"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SFSTurbo UpdateFsDirQuota --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
