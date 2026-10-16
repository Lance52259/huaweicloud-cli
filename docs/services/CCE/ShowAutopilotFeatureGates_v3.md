# ShowAutopilotFeatureGates

该API用于查询特性开关状态
> 集群管理的URL格式为：https://Endpoint/uri。其中uri为资源路径，也即API访问的路径。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /autopilot/v3.1/feature-gates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCE ShowAutopilotFeatureGates/v3 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  kind
    string    **参数解释：**
    API类型。
    **约束限制：**
    该值不可修改
    **取值范围：**
    - Configuration
    
    **默认取值：**
    不涉及
  apiVersion
    string    **参数解释：**
    API版本。
    **约束限制：**
    该值不可修改
    **取值范围：**
    - v3.1
    
    **默认取值：**
    不涉及
  spec.{*}
    object    **参数解释：**
    特性开关详情
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apiVersion": "v3.1",
  "kind": "Configuration",
  "spec": {
    "enableBilling": true
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
