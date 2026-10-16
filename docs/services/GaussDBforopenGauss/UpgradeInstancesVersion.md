# UpgradeInstancesVersion

GaussDB批量实例版本升级。包括灰度升级，就地升级、热补丁升级三种升级方式。
就地升级：
就地升级需要停止业务进行，会一次性升级集群中所有节点。就地升级需要暂停业务30分钟来升级。
灰度升级：
升级自动提交：所有节点进程一起升级，在升级过程中有大概10秒的业务中断，不阻塞其他业务操作。
升级待观察：升级待观察，将数据库升级过程细分为升级，提交两个阶段。升级阶段可以根据部署方式细分为按分片或者按az的滚动升级，提交阶段可以对升级完成后的实例进行业务测试，根据需要可以选择提交升级，或者升级回退。每个主dn或者cn组件升级就有一次10秒业务中断。升级过程均是先管理面，再数据面，由备到主的升级方式。 分布式实例：根据分片数滚动升级，每次滚动升级可以根据选择的分片数进行指定分片数量的节点进行升级。 主备版实例：根据AZ数进行滚动升级，每次滚动升级可以根据选择的AZ进行1个分区或者多个分区进行升级。
热补丁升级：
升级自动提交：热补丁自动升级并提交，中间无业务中断，仅修复产品bug。
提交升级：提交升级。在升级完成，进入提交阶段时。业务测试正常后提交升级，完成本次升级流程。
升级回退：升级回退，在升级完成，进入提交阶段时。可以根据需要回退本次升级，回退到升级前的版本。
批量实例可升级版本大于当前所有实例的引擎版本，且选择的所有实例，其升级方式和操作方式要保持一致。
若批量实例升级方式是灰度升级，默认升级所有az和分片。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/db-upgrade`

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
  --instance_ids.[N]
    required    array<string>    body    批量实例ID。
  --upgrade_type
    required    string    body    实例升级类型，包括就地升级，灰度升级、热补丁升级三种。
  --target_version
    optional    string    body    批量实例升级目标版本，非必填。如果未传值灰度升级和就地升级默认升级到当前实例的优选版本，热补丁升级无需传该值，默认升级实例所有可升级热补丁。
  --upgrade_action
    optional    string    body    实例升级操作，就地升级无需传值。灰度升级包括升级自动提交，升级待观察，提交升级，升级回退四种。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss UpgradeInstancesVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss UpgradeInstancesVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "target_version": "value",
    "upgrade_action": "value",
    "upgrade_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss UpgradeInstancesVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_ids.[N]
    array<string>    任务id。
  succeeded_num
    integer    下发成功的实例数量。
  failed_num
    integer    下发失败的实例数量。
  failed_instance_ids.[N]
    array<string>    下发失败的实例ID列表。
  error_messages.[N]
    array<string>    下发失败错误信息列表。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "error_messages": [
    "实例状态异常，无法进行该操作"
  ],
  "failed_instance_ids": [
    "cc0ae5c47bf94834bf9e44138f7f995ain14"
  ],
  "failed_num": 1,
  "job_ids": [
    "2b414788a6004883a02390e2eb0ea227",
    "aa414788a6004883a02390e2eb0ea228"
  ],
  "succeeded_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
