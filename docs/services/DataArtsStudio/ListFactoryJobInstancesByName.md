# ListFactoryJobInstancesByName

根据作业名称精确查询作业实例列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/factory/jobs/{{job_name}}/instances/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间ID
  --job_name
    required    string    path    作业名称
  --force_success
    optional    boolean    query    status为success的时候使用，true则筛选出强制成功的作业实例默认值：false
  --ignore_success
    optional    boolean    query    status为success的时候使用，true则筛选出忽略失败的作业实例默认值：false
  --instance_type
    optional    string    query    作业调度方式:
    -0:正常调度
    -2:手工调度
    -5:补数据
    -6:子作业调度
    -7:单次调度
  --limit
    optional    integer    query    分页返回结果，指定每页最大记录数。
    范围[1,1000]
    默认值：10
  --max_plan_time
    optional    integer    query    返回作业实例开始时间小于max_plain_time的作业实例，单位为毫秒ms，默认设置为当前时间。
  --min_plan_time
    optional    integer    query    返回作业实例开始时间大于min_plain_time的作业实例，单位为毫秒ms，默认设置为查询当天0点，最大可支持查询一个月。
  --offset
    optional    integer    query    分页的起始页，默认值为0。取值范围大于等于0。
  --status
    optional    string    query    实例运行状态:
    - waiting：等待运行
    - running：运行中
    - success：运行成功
    - fail： 运行失败
    - running-exception：运行异常
    - pause： 暂停
    - manual-stop：取消
    - skip-by-depend：跳过
    - freeze：冻结
    默认查全部
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListFactoryJobInstancesByName --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListFactoryJobInstancesByName --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "job_name": "value",
    "project_id": "value"
  },
  "query": {
    "force_success": true,
    "ignore_success": true,
    "instance_type": "value",
    "limit": 1,
    "max_plan_time": 1,
    "min_plan_time": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListFactoryJobInstancesByName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总记录数
  instances.[N].job_name
    string    作业名称。如果要查询指定批处理作业的实例列表，jobName就是批处理作业名。如果要查询实时作业下某个节点关联的子作业，jobName格式为[实时作业名称]_[节点名称]。
  instances.[N].status
    string    实例运行状态：
    - waiting：等待运行
    - running：运行中
    - success：运行成功
    - fail： 运行失败
    - running-exception：运行异常
    - pause： 暂停
    - manual-stop：取消
    - skip-by-depend：跳过
    - freeze：冻结
  instances.[N].job_instance_name
    string    作业实例运行时日志记录的实例名称, 非作业定义的名称
  instances.[N].plan_time
    integer    作业实例计划执行时间
  instances.[N].start_time
    integer    作业实例实际执行开始时间
  instances.[N].end_time
    integer    作业实例实际执行结束时间
  instances.[N].execute_time
    integer    执行耗时，单位：毫秒
  instances.[N].instance_id
    integer    作业实例id
  instances.[N].instance_type
    integer    作业实例类型
  instances.[N].submit_time
    integer    作业提交运行时间
  instances.[N].job_id
    integer    作业id
  instances.[N].version
    integer    作业实例版本
  instances.[N].force_success
    boolean    作业实例状态筛选为强制成功
  instances.[N].ignore_success
    boolean    作业实例状态筛选为忽略失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "end_time": 1551671598000,
      "execute_time": 3,
      "force_success": false,
      "ignore_success": false,
      "instance_id": 34765,
      "instance_type": 2,
      "job_id": 608627,
      "job_instance_name": "job_3607",
      "job_name": "job_batch",
      "plan_time": 1551671580000,
      "start_time": 1551671580000,
      "status": "success",
      "submit_time": 1550910278706,
      "version": 1
    },
    {
      "end_time": 1551671538000,
      "execute_time": 3,
      "force_success": false,
      "ignore_success": false,
      "instance_id": 34764,
      "instance_type": 5,
      "job_id": 608627,
      "job_instance_name": "job_3607",
      "job_name": "job_batch",
      "plan_time": 1551671520000,
      "start_time": 1551671521000,
      "status": "success",
      "submit_time": 1550910278706,
      "version": 1
    }
  ],
  "total": 47
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLF.0100",
  "error_msg": "The job does not exists."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
