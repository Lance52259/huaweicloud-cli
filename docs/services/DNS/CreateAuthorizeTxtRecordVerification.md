# CreateAuthorizeTxtRecordVerification

用户在主域名所属DNS服务商处添加TXT类型解析记录后，调用当前接口验证子域名授权状态。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2/authorize-txtrecord/{{id}}/verify`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    授权请求ID。
```

## 请求示例

```bash
hcloud DNS CreateAuthorizeTxtRecordVerification --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释：**
    授权状态。
    **取值范围：**
    - CREATED：已创建
    - VERIFIED：已验证
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "VERIFIED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
