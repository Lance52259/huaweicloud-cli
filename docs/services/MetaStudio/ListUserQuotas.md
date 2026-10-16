# ListUserQuotas

查询子账户（IAM用户）配额。 只有根账户可查询。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/user/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询。
  --user_id
    optional    string    query    用户id
```

## 请求示例

1. 执行 `hcloud MetaStudio ListUserQuotas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ListUserQuotas --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "user_id": "value"
  }
}
```

```bash
hcloud MetaStudio ListUserQuotas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    子账户总数。
  assets.[N].user_id
    string    子账户（用户）ID。
  assets.[N].quota.modeling_count_2d_model
    integer    分身数字人训练模型数量。-1表示无限制。
  assets.[N].quota.modeling_count_2d_model_flexus
    integer    分身数字人flexus版训练模型数量。-1表示无限制。
  assets.[N].quota.video_time_2d_model
    number    分身数字人视频制作内容时间，单位分钟。-1表示无限制。
  assets.[N].quota.video_time_flexus_2d_model
    number    分身数字人视频制作flexus版内容时间，单位分钟。-1表示无限制。
  assets.[N].quota.voice_clone_basic
    integer    声音克隆基础版。-1表示无限制。
  assets.[N].quota.voice_clone_middle
    integer    声音克隆进阶版。-1表示无限制。
  assets.[N].quota.voice_clone_advance
    integer    声音克隆高级版。-1表示无限制。
  assets.[N].quota.voice_clone_flexus
    integer    声音克隆flexus版。-1表示无限制。
  assets.[N].usage.modeling_count_2d_model
    integer    分身数字人训练模型数量。-1表示无限制。
  assets.[N].usage.modeling_count_2d_model_flexus
    integer    分身数字人flexus版训练模型数量。-1表示无限制。
  assets.[N].usage.video_time_2d_model
    number    分身数字人视频制作内容时间，单位分钟。-1表示无限制。
  assets.[N].usage.video_time_flexus_2d_model
    number    分身数字人视频制作flexus版内容时间，单位分钟。-1表示无限制。
  assets.[N].usage.voice_clone_basic
    integer    声音克隆基础版。-1表示无限制。
  assets.[N].usage.voice_clone_middle
    integer    声音克隆进阶版。-1表示无限制。
  assets.[N].usage.voice_clone_advance
    integer    声音克隆高级版。-1表示无限制。
  assets.[N].usage.voice_clone_flexus
    integer    声音克隆flexus版。-1表示无限制。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "MSS.00000001",
  "error_msg": "Unauthorized"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MSS.00000005",
  "error_msg": "Forbidden"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
