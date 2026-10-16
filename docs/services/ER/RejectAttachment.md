# RejectAttachment

拒绝共享连接创建

- 云服务：ER（ER）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/enterprise-router/{{er_id}}/attachments/{{attachment_id}}/reject`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --attachment_id
    required    string    path    连接ID
  --er_id
    required    string    path    企业路由器实例ID
```

## 请求示例

```bash
hcloud ER RejectAttachment --cli-profile=profileName --project_id=value --attachment_id=value --er_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachment": {
    "created_at": "2020-03-11T15:13:31Z",
    "description": "VPC连接,",
    "id": "6f83b848-8331-4271-ac0c-ef94b7686402,",
    "name": "vpc attachment,",
    "project_id": "0605767a9980d5762fbcc00b3537e757",
    "resource_id": "b715e131-3371-4e17-a2de-4f669e24439a",
    "resource_project_id": "0605767a9980d5762fbcc00b3537e751",
    "resource_type": "VPC",
    "state": "avaliable",
    "tags": null,
    "updated_at": "2020-03-11T15:13:31Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
