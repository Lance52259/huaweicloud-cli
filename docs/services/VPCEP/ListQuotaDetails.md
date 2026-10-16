# ListQuotaDetails

查询用户的资源配额，包括终端节点服务和终端节点。

- 云服务：VPCEP（VPCEP）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    optional    string    query    资源类型。
     - endpoint_service：终端节点服务
     - endpoint：终端节点
```

## 请求示例

```bash
hcloud VPCEP ListQuotaDetails --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    资源类型。支持根据资源类型过滤查询指定类型的配额。
     - endpoint_service：终端节点服务
     - endpoint：终端节点
  quotas.resources.[N].used
    integer    已创建的资源个数。
    取值范围：0~quota数。
  quotas.resources.[N].quota
    integer    资源的最大配额数。
    取值范围：各类型资源默认配额数的最大值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 150,
        "type": "endpoint",
        "used": 4
      },
      {
        "quota": 100,
        "type": "endpoint_service",
        "used": 10
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
