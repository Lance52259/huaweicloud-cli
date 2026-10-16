# ShowPoolStatistics

资源池统计接口用于获取指定资源池的统计信息。该接口适用于以下场景：当需要了解资源池的资源使用情况、分配情况或利用率时，用户可通过此接口获取资源池的统计数据。使用该接口的前提条件是资源池已存在且用户具有管理员权限。调用接口成功后，系统将返回资源池的统计信息，包括资源使用总量、已分配量、利用率及资源分配趋势等数据。若资源池不存在、用户无权限操作或资源池当前不可用，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/statistics/pools`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspaceId
    optional    string    query    **参数解释**：工作空间，默认值为0。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowPoolStatistics --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  statistics.status.creating
    integer    **参数描述**： 正在创建中的资源池统计信息。
    **取值范围**： 不涉及。
  statistics.status.created
    integer    **参数描述**： 创建成功的资源池数量。
    **取值范围**： 不涉及。
  statistics.status.failed
    integer    **参数描述**： 最近三天内创建失败的资源池数量，最大值为500。
    **取值范围**： 不涉及。
  statistics.status.pending
    integer    **参数描述**： 等待中的资源池数量，通常是未支付的包周期资源池。
    **取值范围**： 不涉及。
  operationTime
    string    **参数描述**： 统计的时间。
    **取值范围**： 不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operationTime": "2022-12-05 11:15:59.329633162 +0000 UTC",
  "statistics": {
    "status": {
      "created": 3,
      "creating": 0,
      "failed": 1,
      "pending": 0
    }
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ModelArts.50005000",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
