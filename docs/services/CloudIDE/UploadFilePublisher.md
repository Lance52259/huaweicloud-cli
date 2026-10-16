# UploadFilePublisher

文件上传归一化

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`POST /v2/fileservice/file/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-publisher-token
    optional    string    header    发布商凭证,x-publisher-token和X-Auth-Token必传一个
  --chunk_index
    required    integer    formData    分片索引，第几个分片 取值范围：1-100
  --chunk_md5
    required    string    formData    文件分片的md5,用于校验文件分片是否完整
  --file
    required    file    formData    文件
  --merge
    required    boolean    formData    是否合并已上传的分片（包含本次分片内容）,true
  --override
    required    boolean    formData    是否覆盖原有文件
  --parent_file_name
    required    string    formData    父文件名称
  --parent_file_size
    required    integer    formData    父文件大小
  --total_chunk_num
    required    integer    formData    总分片数 0-100
  --parent_file_sha256
    optional    string    formData    父文件hash，用于校验合并后的文件
  --publisher_id
    optional    string    formData    传用户token时，此字段为必传项
  --task_id
    optional    string    formData    上传任务的唯一标识，第一次上传分片时可不传
```

## 请求示例

1. 执行 `hcloud CloudIDE UploadFilePublisher --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudIDE UploadFilePublisher --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "chunk_index": 1,
    "chunk_md5": "value",
    "file": "path/to/file",
    "merge": true,
    "override": true,
    "parent_file_name": "value",
    "parent_file_sha256": "value",
    "parent_file_size": 1,
    "publisher_id": "value",
    "task_id": "value",
    "total_chunk_num": 1
  }
}
```

```bash
hcloud CloudIDE UploadFilePublisher --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    object    返回值
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "task_id": "597a3fc9-a023-48fa-93bd-14386bf5936b"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
