# UpdateBucketAuthorized

用户可以通过该接口将OBS桶授权给点播服务或取消点播服务的授权。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/asset/authority`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --bucket
    required    string    body    OBS桶名称。
  --operation
    required    string    body    是否进行桶授权。
    
    取值如下：
    - 0：取消授权。
    - 1：授权。
```

## 请求示例

```bash
hcloud VOD UpdateBucketAuthorized --cli-profile=profileName --project_id=value --bucket=value --operation=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
