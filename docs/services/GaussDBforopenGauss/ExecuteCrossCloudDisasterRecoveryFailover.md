# ExecuteCrossCloudDisasterRecoveryFailover

容灾升主failover（灾备实例端下发）。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3.5/{{project_id}}/instances/{{instance_id}}/disaster-recovery/failover`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
      - zh-cn
      - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    实例id。
  --disaster_type
    required    string    body    容灾类型。
  --is_support_restore
    optional    boolean    body    是否支持容灾回切(仅支持数据库版本大于等于3.100)
      - true支持
      - false不支持(默认false)
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterRecoveryFailover --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterRecoveryFailover --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "disaster_type": "value",
    "is_support_restore": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ExecuteCrossCloudDisasterRecoveryFailover --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
"8bf0175e-562e-45f6-942a-2e2c72c577d7"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
