# CreateAgenciesTask

开启或关闭"委托授权", 开启后，媒体处理服务将拥有您所有桶的读写权限，子账号不支持委托授权。


- 云服务：MPC（MPC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/agencies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project_Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息, 与路径参数中的项目ID相同。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --operate_type
    required    string    body    操作标记，取值[CREATED,CANCELED]，CREATED表示授权, CANCELED表示取消授权
  --project_id
    optional    string    body    委托任务租户Id
```

## 请求示例

```bash
hcloud MPC CreateAgenciesTask --cli-profile=profileName --project_id=value --operate_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MPC.10223",
  "error_msg": "An agency has been created."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
