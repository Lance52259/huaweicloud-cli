# ShowMgmtSiteStatus

终端通过会控查询会管状态。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/mmc/control/confmaintain/queryMgmtSiteStatus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Schema-Type
    optional    string    header    模版类型。
```

## 请求示例

```bash
hcloud Meeting ShowMgmtSiteStatus --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    管理站点状态 NORMAL:正常  FAULT:故障
  redirectJoinUrl
    string    链接入会跳转url
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "redirectJoinUrl": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
