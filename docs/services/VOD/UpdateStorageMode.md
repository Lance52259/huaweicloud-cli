# UpdateStorageMode

## 接口功能 ##
  修改媒资文件在obs的存储模式<br/>


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/asset/storage-mode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --asset_id
    required    string    body    原媒资id
  --storage_mode
    required    string    body    存储模式。
    取值如下：
    - STANDARD：标准存储。
    - WARM：低频存储。
    - COLD：归档存储。
  --days
    optional    integer    body    从归档转标准存储且选择临时恢复时临时恢复时间。
  --restore_mode
    optional    string    body    归档恢复方式。
    取值如下：
    - TEMP：临时
    - FOREVER：永久
  --restore_tier
    optional    string    body    归档恢复选项，快速恢复EXPEDITED，标准恢复STANDARD，默认快速恢复
```

## 请求示例

1. 执行 `hcloud VOD UpdateStorageMode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VOD UpdateStorageMode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "asset_id": "value",
    "days": 1,
    "restore_mode": "value",
    "restore_tier": "value",
    "storage_mode": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VOD UpdateStorageMode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_result_array.[N].asset_id
    string    媒资ID
  task_result_array.[N].status
    string    修改媒资存储状态任务下发成功与否，SUCCEED成功，FAILED失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_result_array": [
    {
      "asset_id": "string",
      "status": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
