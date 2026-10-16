# ShowComparePolicy

查询对比策略。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/compare-policy`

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
```

## 请求示例

```bash
hcloud DRS ShowComparePolicy/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  period
    string    对比时间。
  status
    string    对比策略状态。
    - OPEN：开启
    - CLOSED：关闭
    - NO_SUPPORT：不支持
  begin_time
    string    对比开始时间。
  end_time
    string    对比结束时间。
  compare_type.[N]
    array<string>    对比类型：
    - object_comparison：对象对比。
    - lines：行对比。
    - account：用户对比。
  next_compare_time
    string    下次对比时间，UTC时间，例如：2023-06-12T08:00:00Z
  compare_policy
    string    对比策略。
    - normal：普通对比
    - manyToOne：多对一对比
  interval_hour
    integer    间隔时间。
  conflict_strategy
    string    **参数解释：**
    冲突策略。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    默认取值：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": "08:00:00",
  "compare_policy": "normal",
  "compare_type": [
    "lines",
    "account",
    "object_comparison"
  ],
  "conflict_strategy": "cover",
  "end_time": "10:00:00",
  "next_compare_time": "2023-06-12T08:00:00Z",
  "period": "* * 1,2,3,4,5,6,7",
  "status": "OPEN"
}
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
