# ShowMissingIndexTrend

获取缺失索引趋势

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/missing-index/get-missing-index-trend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud DAS ShowMissingIndexTrend --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trend_list.[N].collect_time
    integer    采集时间
  trend_list.[N].total_missing_index_count
    integer    索引缺失总数
  user_cost_trend.percent_le10_count
    integer    百分比小于等于10%的数量
  user_cost_trend.percent10_to50_count
    integer    百分比大于10%小于等于50%的数量
  user_cost_trend.percent50_to80_count
    integer    百分比大于50%小于等于80%的数量
  user_cost_trend.percent_gl80_count
    integer    百分比大于80%的数量
  user_impact_trend.percent_le10_count
    integer    百分比小于等于10%的数量
  user_impact_trend.percent10_to50_count
    integer    百分比大于10%小于等于50%的数量
  user_impact_trend.percent50_to80_count
    integer    百分比大于50%小于等于80%的数量
  user_impact_trend.percent_gl80_count
    integer    百分比大于80%的数量
  user_seek_trend.last_day_user_seek_count
    integer    近1天用户访问条数
  user_seek_trend.last_week_user_seek_count
    integer    近1周用户访问条数
  user_seek_trend.last_two_week_user_seek_count
    integer    近2周用户访问条数
  user_seek_trend.last_month_user_seek_count
    integer    近1月用户访问条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
