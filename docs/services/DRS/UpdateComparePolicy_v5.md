# UpdateComparePolicy

修改周期性对比的对比策略，目前仅MySQL->MySQL、MySQL->GaussDB(DWS)、TaurusDB->MySQL、MySQL-GaussDB集中式，GaussDB分布式-GaussDB集中式，GaussDB集中式-MySQL，GaussDBV1-GaussDB集中式，GaussDB集中式-GaussDBV1，GaussDB集中式-GaussDB集中式，OpenGauss-GaussDB分布式，OpenGauss-GaussDB集中式，GaussDB集中式-Oracle，Oracle-GaussDB集中式，GaussDB分布式-GaussDB分布式，GaussDB分布式-Oracle，Oracle-GaussDB分布式，MySQL-TaurusDB，TaurusDB-TaurusDB，GaussDB集中式-GaussDB透明多写，GaussDB分布式-GaussDB透明多写，GaussDB透明多写-GaussDB透明多写，GaussDB透明多写-GaussDB分布式，GaussDB透明多写-GaussDB集中式，Oracle-GaussDB透明多写，GaussDB透明多写-Oracle，DB2-GaussDB分布式，DB2-GaussDB集中式，GaussDB分布式-DB2，GaussDB集中式-DB2同步任务，MySQL->MySQL、MySQL->TaurusDB迁移任务，MySQL->MySQL、MySQL-TaurusDB、TaurusDB->TaurusDB、DDM->DDM、DDS-DDS灾备任务支持对比策略设置。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/jobs/{{job_id}}/compare-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --action
    required    string    body    对比策略开关-open|close。
  --begin_time
    optional    string    body    对比策略生效开始时间，UTC时间，24小时制，时间格式HH:mm:ss，例如：00:00:00，表示UTC时间的00:00:00，北京时间（UTC+08:00）的08:00:00。
  --compare_policy
    optional    string    body    对比策略：
    - normal：普通对比。
    - manyToOne：多对一对比。
  --compare_type.[N]
    optional    array<string>    body    对比类型列表：
    - object_comparison：对象对比。
    - lines：行对比。
    - account：用户对比。
    - contents: 内容对比。
  --conflict_strategy
    optional    string    body    **参数解释：**
    冲突策略。
    **约束限制：**
    对存在正在执行中的对比任务时的周期性对比策略
    支持链路范围：MySQL-MySQL、MySQL-TaurusDB迁移、MySQL-MySQL同步，MySQL-GaussDB集中式，GaussDB分布式-GaussDB集中式，GaussDB集中式-MySQL，GaussDBV1-GaussDB集中式，GaussDB集中式-GaussDBV1，MySQL-MySQL灾备，GaussDB集中式-GaussDB集中式，OpenGauss-GaussDB分布式，OpenGauss-GaussDB集中式，GaussDB集中式-Oracle，Oracle-GaussDB集中式，GaussDB分布式-GaussDB分布式，GaussDB分布式-Oracle，Oracle-GaussDB分布式，MySQL-TaurusDB，TaurusDB-TaurusDB，TaurusDB-MySQL，GaussDB集中式-GaussDB透明多写，GaussDB分布式-GaussDB透明多写，GaussDB透明多写-GaussDB透明多写，GaussDB透明多写-GaussDB分布式，GaussDB透明多写-GaussDB集中式，Oracle-GaussDB透明多写，GaussDB透明多写-Oracle，DB2-GaussDB分布式，DB2-GaussDB集中式，GaussDB分布式-DB2，GaussDB集中式-DB2
    **取值范围：**
    cover: 覆盖表示取消正在执行的任务，开始新对比
    ignore：忽略表示忽略本次周期性对比
    **默认取值：**
    不涉及
  --end_time
    optional    string    body    对比策略生效结束时间，UTC时间，24小时制，时间格式HH:mm:ss，例如：04:00:00，表示UTC时间的04:00:00，北京时间（UTC+08:00）的12:00:00。
  --interval_hour
    optional    integer    body    间隔时间，按小时对比时填写，表示每隔多久执行一次对比，单位是小时。
  --period
    optional    string    body    对比策略周期。
    - 每周对比：格式示例：“* * 1,3,5” ，其中“1,3,5”对应星期一、星期三、星期五，根据实际填写。
    - 每天对比：固定填写“* * 1,2,3,4,5,6,7”。
    - 按小时对比：固定填写“* * 1,2,3,4,5,6,7”。
```

## 请求示例

1. 执行 `hcloud DRS UpdateComparePolicy/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UpdateComparePolicy/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "begin_time": "value",
    "compare_policy": "value",
    "compare_type": [
      {}
    ],
    "conflict_strategy": "value",
    "end_time": "value",
    "interval_hour": 1,
    "period": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DRS UpdateComparePolicy/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    空响应体。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
