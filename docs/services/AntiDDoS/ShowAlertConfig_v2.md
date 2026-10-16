# ShowAlertConfig

查询用户配置信息，用户可以通过此接口查询是否接收某类告警，同时可以配置是手机短信还是电子邮件接收告警信息。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/warnalert/alertconfig/query`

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
hcloud AntiDDoS ShowAlertConfig/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  topic_urn
    string    告警群组的唯一标识
  display_name
    string    告警群组描述
  warn_config.antiDDoS
    boolean    DDoS攻击
  warn_config.back_doors
    boolean    网页后门
  warn_config.bruce_force
    boolean    暴力破解（系统登录，FTP，DB）
  warn_config.high_privilege
    boolean    数据库进程权限过高
  warn_config.remote_login
    boolean    异地登录提醒
  warn_config.send_frequency
    integer    取值范围：
    - 0：表示每天一次
    - 1：表示半小时一次
    
    对于HID必选。
  warn_config.waf
    boolean    保留字段
  warn_config.weak_password
    boolean    弱口令（系统，数据库）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "display_name": null,
  "topic_urn": null,
  "warn_config": {
    "antiDDoS": false,
    "back_doors": false,
    "bruce_force": false,
    "high_privilege": false,
    "remote_login": false,
    "send_frequency": 0,
    "waf": false,
    "weak_password": false
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
