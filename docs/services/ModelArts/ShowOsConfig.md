# ShowOsConfig

查询OS的配置参数接口用于获取ModelArts OS服务的配置参数，如网络网段、用户资源配额等。该接口适用于以下场景：当需要了解当前ModelArts OS服务的网络配置、资源分配情况或进行系统管理时，用户可通过此接口查询相关的配置参数。使用该接口的前提条件是用户具有访问ModelArts OS服务的权限，且服务处于正常运行状态。查询操作完成后，用户将获得指定的配置参数信息，便于进行后续的资源规划或系统优化。若用户无权限访问、服务不可用或请求参数无效，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/os-user-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ModelArts ShowOsConfig --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  networkCidrs.[N]
    array<string>    **参数解释**：网络配置项。
  networkQuota
    integer    **参数解释**：用户可创建网络个数配额。
    **取值范围**：不涉及
  poolQuota
    integer    **参数解释**：用户可创建资源池个数配额。
    **取值范围**：不涉及
  poolHighAvailable
    boolean    **参数解释**：当前环境/局点是否支持创建高可用资源池。
    **取值范围**：
    - true：支持
    - false：不支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "networkCidrs": [
    "192.168.0.0/24",
    "172.16.31.0/16"
  ],
  "networkQuota": 15,
  "poolHighAvailable": true,
  "poolQuota": 15
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
