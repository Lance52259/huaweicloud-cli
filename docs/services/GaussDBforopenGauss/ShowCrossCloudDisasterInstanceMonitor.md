# ShowCrossCloudDisasterInstanceMonitor

查询实例容灾监控实时状态。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.5/{{project_id}}/instances/{{instance_id}}/disaster-recovery/monitor`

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
    optional    string    query    容灾类型
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ShowCrossCloudDisasterInstanceMonitor --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  status
    string    容灾状态。
  rpo
    string    数据恢复点目标。
  rto
    string    数据恢复时间目标。
  rpo_threshold
    string    rpo阈值。
  rto_threshold
    string    rto阈值。
  switchover_progress
    string    主从切换进度。该值为一个百分数。例如：40%。
  failover_progress
    string    容灾升主进度。该值为一个百分数。例如：40%。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failover_progress": "",
  "instance_id": "b3692282395340c5b5421ecf3d7bd6adin14",
  "rpo": "0",
  "rpo_threshold": "10",
  "rto": "0",
  "rto_threshold": "900",
  "status": "archive",
  "switchover_progress": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
