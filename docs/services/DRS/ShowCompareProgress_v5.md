# ShowCompareProgress

查询运行中对比任务的对比进度。
说明：
- 目前仅MySQL->MySQL、MySQL->GaussDB主备、GaussDB分布式->GaussDB分布式、GaussDB主备->MySQL、GaussDBv1->GaussDB主备、GaussDB主备->GaussDBv1的同步任务与独立校验任务支持查看对比进度。
- 运行中的行对比与内容对比支持。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/compare-progress/{{compare_job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
    -en-us：英文
    -zh-cn：中文
  --compare_job_id
    required    string    path    对比任务ID。
  --job_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud DRS ShowCompareProgress/v5 --cli-profile=profileName --project_id=value --compare_job_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  full_info.progress
    number    增量数据对比进度，单位为%。
  full_info.src_speed
    string    全量数据对比速率。
  full_info.recheck_entities
    integer    差异待复查行数。
  incre_info.delay
    number    增量对比时延，若时延为0表示所有增量数据都已对比完成。
  incre_info.src_speed
    string    增量数据对比速率。
  incre_info.rps
    integer    每秒对比行数。
  incre_info.log_point
    string    增量位点。
  incre_info.recheck_entities
    integer    差异待复查行数。
  global_info.src_speed
    string    全局对比速率。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "full_info": {
    "progress": 100,
    "recheck_entities": 0,
    "src_speed": "0.00B/s"
  },
  "global_info": {
    "src_speed": "0.00B/s"
  },
  "incre_info": {
    "delay": 9.58,
    "log_point": "951de1d2-61ee-11f0-8081-fa163ef20ddd:51",
    "recheck_entities": 0,
    "rps": 0,
    "src_speed": "0.00B/s"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task information not found."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
