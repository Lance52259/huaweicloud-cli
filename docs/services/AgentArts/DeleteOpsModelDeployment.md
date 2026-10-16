# DeleteOpsModelDeployment

本接口用于彻底销毁指定的模型优化任务模型部署实例。除了清除数据库记录，还会联动底层平台彻底释放挂载的算力空间，操作不可逆。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/ops/model-deployments/{{deployment_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --deployment_id
    required    string    path    **参数解释：**
    模型部署任务ID，获取方法请参见查询模型部署列表。
    
    **约束限制：**
    不涉及
    
    **取值范围：**
    真实存在的部署ID字符串。
    
    **默认取值：**
    无
```

## 请求示例

```bash
hcloud AgentArts DeleteOpsModelDeployment --cli-profile=profileName --deployment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.07000101",
  "error_msg": "优化任务已存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
