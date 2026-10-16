# ExecuteDeployment

执行部署计划，创建一个边缘业务。单租户默认可创建10个边缘业务。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/deployments/{{deployment_id}}/deploy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --deployment_id
    required    string    path    部署计划ID。
    
    约束：
    - 该接口只能执行指定名称（name）创建的部署计划。
```

## 请求示例

```bash
hcloud IEC ExecuteDeployment --cli-profile=profileName --deployment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    边缘业务ID。
  name
    string    部署计划名称。
  deployment_id
    string    部署计划ID。
  status
    string    边缘业务状态，现存状态有：
    - creating/scheduling/updating：部署中
    - inService：运行中
    - failed：创建失败
    - deleting：删除中
    - delFailed：删除失败
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deployment_id": "87b9a88c-499d-11eb-8a8a-fa1640495574",
  "id": "27101e92-49a7-11eb-8a8a-fa1640495574",
  "job_id": "27123f2849a711eb8a8afa1640495574",
  "name": "edgecloud1",
  "status": "creating"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
