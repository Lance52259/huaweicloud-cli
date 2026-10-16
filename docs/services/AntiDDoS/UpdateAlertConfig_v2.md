# UpdateAlertConfig

更新用户配置信息，用户可以通过此接口更新是否接收某类告警，同时可以配置是手机短信还是电子邮件接收告警信息。

- 云服务：AntiDDoS（AntiDDoS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/warnalert/alertconfig/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --display_name
    required    string    body    告警群组描述。
  --topic_urn
    required    string    body    告警群组的唯一标识。
  --warn_config.antiDDoS
    required    boolean    body    DDoS攻击
  --warn_config.back_doors
    optional    boolean    body    网页后门
  --warn_config.bruce_force
    optional    boolean    body    暴力破解（系统登录，FTP，DB）
  --warn_config.high_privilege
    optional    boolean    body    数据库进程权限过高
  --warn_config.remote_login
    optional    boolean    body    异地登录提醒
  --warn_config.send_frequency
    optional    integer    body    取值范围：
    - 0：表示每天一次
    - 1：表示半小时一次
    
    对于HID必选。
  --warn_config.waf
    optional    boolean    body    保留字段
  --warn_config.weak_password
    optional    boolean    body    弱口令（系统，数据库）
```

## 请求示例

1. 执行 `hcloud AntiDDoS UpdateAlertConfig/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AntiDDoS UpdateAlertConfig/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "display_name": "value",
    "topic_urn": "value",
    "warn_config": {
      "antiDDoS": true,
      "back_doors": true,
      "bruce_force": true,
      "high_privilege": true,
      "remote_login": true,
      "send_frequency": 1,
      "waf": true,
      "weak_password": true
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud AntiDDoS UpdateAlertConfig/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    内部错误码
  error_msg
    string    内部错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "10000000",
  "error_msg": "Ok",
  "task_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
