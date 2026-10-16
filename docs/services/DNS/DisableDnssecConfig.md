# DisableDnssecConfig

关闭公网域名的DNSSEC。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/zones/{{zone_id}}/disable-dnssec`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_id
    required    string    path    公网域名的ID。
```

## 请求示例

```bash
hcloud DNS DisableDnssecConfig --cli-profile=profileName --zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  status
    string    **参数解释：**
    状态。
    **取值范围：**
    DISABLE：关闭
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "status": "DISABLE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
