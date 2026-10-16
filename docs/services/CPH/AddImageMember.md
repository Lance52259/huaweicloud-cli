# AddImageMember

镜像共享,共享镜像给指定账号。
- 镜像只能共享给同region下的其他[华为云](tag:hws,hws_hk)账号(project_id)。
- 同一镜像最多只能共享给10个其他账号。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/images/{{image_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像id。
  --member
    optional    string    body    被共享账号的PROJECT_ID
```

## 请求示例

```bash
hcloud CPH AddImageMember --cli-profile=profileName --project_id=value --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求id
  error_msg
    string    任务错误码说明。
  error_code
    string    任务错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "95f25ae6120643ac9e0effd633b37b98"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
