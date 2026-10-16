# ConfirmFileUpload

资产文件上传完毕后，通过该接口确认上传完成。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/files/{{file_id}}/complete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --file_id
    required    string    path    文件ID。
  --state
    required    string    body    **参数解释**：
    文件上传状态。
    **约束限制**：
    不涉及
    **取值范围**：
    * CREATED：上传完成
    * FAILED：上传失败
    * CANCELLED：取消上传
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud MetaStudio ConfirmFileUpload --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio ConfirmFileUpload --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "state": "value"
  },
  "path": {
    "file_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio ConfirmFileUpload --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MSS.00000004",
  "error_msg": "Internal Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
