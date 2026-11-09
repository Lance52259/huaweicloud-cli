# SetProtectionConfiguration

配置资源保护，资源保护情况发生变动后，相关资源的合规结果可能会发生变化

- 云服务：BCC（BCC）
- 接口版本：v1
- 请求方式：`POST /v1/{{domain_id}}/resources-backup/configurations`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID
  --ids.[N]
    required    array<string>    body    资源ID列表
  --protect_engine
    required    string    body    资源保护采用的方式。分为云备份cbr和数据库db
  --db_backup_policy.differential_period
    optional    string    body    差异备份间隔时间配置。每次自动差异备份的间隔时间。取值范围15、30、60、180、360、720、1440。单位：分钟
  --db_backup_policy.keep_days
    optional    integer    body    备份文件可以保存的天数。取值范围：1-36500天。
  --db_backup_policy.period
    optional    string    body    全量备份周期配置。自动全量备份将在每周对应的UTC日期进行。取值范围：格式为逗号隔开的数字，数字代表星期，取1~7。
  --db_backup_policy.start_time
    optional    string    body    备份时间段。自动备份将在该时间段内触发。取值范围：非空，格式必须为hh:mm-HH:MM且有效，当前时间指UTC时间。HH取值必须比hh大1，mm和MM取值必须相同，且取值必须为00。取值示例：21:00-22:00
  --db_offsite_backup_policy.backup_type
    optional    string    body    指定备份的类型。取值如下：auto：自动全量备份。incremental：自动增量备份。all：同时设置所有备份类型。Db: 数据库。Log：日志
  --db_offsite_backup_policy.destination_project_id
    optional    string    body    设置跨区域备份策略的目标project ID。
  --db_offsite_backup_policy.destination_region
    optional    string    body    设置跨区域备份策略的目标区域ID。
  --db_offsite_backup_policy.keep_days
    optional    integer    body    指定已生成的备份文件可以保存的天数。取值范围：0～1825。保存天数设置为0时，表示关闭跨区域备份策略。
  --local_vaults.[N].encrypted
    optional    boolean    body    是否加密
  --local_vaults.[N].policy_enable
    optional    boolean    body    策略是否启用
  --local_vaults.[N].policy_id
    optional    string    body    策略ID
  --local_vaults.[N].vault_id
    optional    string    body    CBR存储库ID
  --local_vaults.[N].worm
    optional    boolean    body    是否备份锁定
  --remote_vaults.[N].encrypted
    optional    boolean    body    是否加密
  --remote_vaults.[N].policy_enable
    optional    boolean    body    策略是否启用
  --remote_vaults.[N].policy_id
    optional    string    body    策略ID
  --remote_vaults.[N].vault_id
    optional    string    body    CBR存储库ID
  --remote_vaults.[N].worm
    optional    boolean    body    是否备份锁定
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud BCC SetProtectionConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCC SetProtectionConfiguration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "db_backup_policy": {
      "differential_period": 1,
      "keep_days": 1,
      "period": 1,
      "start_time": "21:00-22:00"
    },
    "db_offsite_backup_policy": {
      "backup_type": "auto",
      "destination_project_id": "6e0251c544894fe989f64a4e04da7fc4",
      "destination_region": "region-xx-7",
      "keep_days": 1
    },
    "ids": [
      {}
    ],
    "local_vaults": [
      {
        "encrypted": false,
        "policy_enable": true,
        "policy_id": "03bc7d8d-01fc-4634-87eb-b113b9ee984d",
        "vault_id": "037ac31c-cc58-4fdd-9695-50b1ed4c2590",
        "worm": false
      }
    ],
    "protect_engine": "cbr",
    "remote_vaults": [
      {
        "encrypted": false,
        "policy_enable": true,
        "policy_id": "03bc7d8d-01fc-4634-87eb-b113b9ee984d",
        "vault_id": "037ac31c-cc58-4fdd-9695-50b1ed4c2590",
        "worm": false
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud BCC SetProtectionConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].ids.[N]
    array<string>    资源ID
  [N].code
    integer    状态码
  [N].error_code
    string    错误编码
  [N].error_msg
    string    错误信息
  [N].request_id
    string    bcc向其他云服务请求的requestId
  [N].error_stage
    string    发生错误的阶段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "code": 200,
    "ids": [
      "1"
    ]
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
