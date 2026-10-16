# ListPerformanceResources

查询性能加速资源

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/performance-resources`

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
hcloud eiHealth ListPerformanceResources/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  resources.[N].id
    string    实例ID
  resources.[N].resource_id
    string    资源ID
  resources.[N].name
    string    实例名称
  resources.[N].spec.code
    string    规格编号
  resources.[N].spec.name
    string    规格名称
  resources.[N].availability_zone_id
    string    可用区
  resources.[N].space
    integer    最大容量, 单位GB
  resources.[N].free_space
    number    可用容量，单位GB
  resources.[N].charge_mode
    string    计费模式
  resources.[N].period_num
    integer    购买周期
  resources.[N].running_job_count
    integer    作业运行数
  resources.[N].job_quota
    integer    运行的最大作业数量
  resources.[N].create_time
    string    购买时间
  resources.[N].failure_reason
    string    失败原因
  resources.[N].status
    string    状态
  resources.[N].schedulable
    boolean    资源是否可调度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "resources": [
    {
      "availability_zone_id": "cn-north-7c",
      "charge_mode": 1,
      "create_time": "2021-02-01T14:25:50.000+00:00",
      "free_space": 30,
      "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1",
      "job_quota": 8,
      "name": "instance",
      "period_num": 1,
      "space": 65,
      "spec": {
        "code": "code",
        "name": "name"
      },
      "status": "Deploying"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
