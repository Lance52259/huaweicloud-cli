# ListPerformanceResourceStat

获取性能加速资源上统计信息

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/performance-resources-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    限制量，单次查询总量，必须由数字组成，默认为100，取值范围[1,1000]
  --offset
    optional    integer    query    偏移量，查询起始偏移，必须由数字组成，默认为0，取值范围[0,100000000]
```

## 请求示例

```bash
hcloud eiHealth ListPerformanceResourceStat/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    性能加速资源总数
  performance_resources.[N].id
    string    性能加速资源id
  performance_resources.[N].name
    string    性能加速资源名称
  performance_resources.[N].running_job_count
    integer    当前运行中的作业总数
  performance_resources.[N].schedulable
    boolean    资源是否可调度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "performance_resources": [
    {
      "id": "0025ec57-9403-4a67-ae5f-ff79ffa847f7",
      "name": "sfs-9403-4a67",
      "running_job_count": 1,
      "schedulable": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
