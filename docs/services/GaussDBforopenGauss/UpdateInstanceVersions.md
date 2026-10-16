# UpdateInstanceVersions

GaussDB实例版本升级。包括灰度升级，就地升级，热补丁升级等三种升级方式。 

- 就地升级：

  就地升级需要停止业务进行，会一次性升级集群中所有节点。就地升级需要暂停业务30分钟来升级。 

- 灰度升级： 

  每个主DN或者CN组件升级就有一次10秒业务中断。升级过程均是先管理面，再数据面，由备到主的升级方式。灰度升级支持升级自动提交和升级待观察两种操作方式。

  - 升级自动提交：所有节点进程一起升级，在升级过程中有大概10秒的业务中断，不阻塞其他业务操作。 

  - 升级待观察：升级待观察，将数据库升级过程细分为升级，提交两个阶段。

    - 升级阶段可以根据部署方式细分为按分片或者按AZ的滚动升级。

      - 分布式实例：根据分片数滚动升级。
      - 集中式实例：根据AZ数进行滚动升级。 

    - 提交阶段可以对升级完成后的实例进行业务测试，根据需要可以选择提交升级或者升级回退。

      - 提交升级：提交升级。在升级完成，进入提交阶段时。业务测试正常后提交升级，完成本次升级流程。

      - 升级回退：升级回退，在升级完成，进入提交阶段时。可以根据需要回退本次升级，回退到升级前的版本。

- 热补丁升级

  - 升级自动提交：热补丁自动升级并提交，中间无业务中断。

  - 升级回退：热补丁回退，无业务中断时间。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instance/{{instance_id}}/db-upgrade`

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
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --upgrade_type
    required    string    body    **参数解释**:
    实例升级类型，区分大小写。包括就地升级，灰度升级，热补丁升级三种，三种升级方式的异同，详见接口描述。
    **约束限制**:
    不涉及。
    **取值范围**:
    - inplace：就地升级。
    - grey：灰度升级。
    - hotfix：热补丁升级。
    
    **默认取值**:
      不涉及。
  --target_version
    optional    string    body    **参数解释**:
    实例升级目标版本。
    **约束限制**:
    - 热补丁升级场景下支持传入多个热补丁版本。
    
    **取值范围**:
      不涉及。
    **默认取值**:
    不涉及。
  --upgrade_action
    optional    string    body    **参数解释**:
    实例升级操作，区分大小写。
    实例升级类型是就地升级时非必选。
    灰度升级包括升级自动提交、升级待观察、提交升级和升级回退四种。
    热补丁升级包括升级自动提交，升级回退两种。
    **约束限制**:
    不涉及。
    **取值范围**:
    - upgradeAutoCommit：升级自动提交。
    - upgrade：升级待观察。
    - commit：提交升级。
    - rollback：升级回退。
    
    **默认取值**:
      不涉及。
  --upgrade_az
    optional    string    body    **参数解释**:
    灰度升级，升级待观察AZ值，升级待观察时必填。可以支持多AZ一起升级，AZ之间以英文逗号分隔。不能填入不属于该实例的AZ值。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --upgrade_shard_num
    optional    integer    body    **参数解释**:
    分布式实例灰度升级，滚动升级分片数。分布式实例灰度升级，升级待观察必填。该值不能大于实例未升级分片总数。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss UpdateInstanceVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss UpdateInstanceVersions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "target_version": "value",
    "upgrade_action": "value",
    "upgrade_az": "value",
    "upgrade_shard_num": 1,
    "upgrade_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss UpdateInstanceVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    **参数解释**:
    任务ID。按需实例时仅返回任务ID。
    **取值范围**:
    不涉及。
  order_id
    string    **参数解释**:
    订单ID。包周期实例时仅返回订单ID。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "2b414788a6004883a02390e2eb0ea227"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
