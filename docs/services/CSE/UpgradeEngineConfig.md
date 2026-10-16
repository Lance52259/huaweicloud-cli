# UpgradeEngineConfig

更新微服务引擎配置，更新ServiceComb专享版引擎与注册配置中心引擎的配置

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/enginemgr/engines/{{engine_id}}/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    如果不带则默认企业项目为"default"，ID为"0"
  --engine_id
    required    string    path    更新的引擎Id
  --authType
    required    string    body    authType安全认证类型，支持填写NONE和RBAC。
```

## 请求示例

```bash
hcloud CSE UpgradeEngineConfig --cli-profile=profileName --project_id=value --engine_id=value --authType=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    创建的微服务引擎ID
  name
    string    创建的微服务引擎名称
  jobId
    integer    微服务引擎执行的任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "string",
  "jobId": 0,
  "name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
