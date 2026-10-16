# ShowIncrementComponentsDetail

查询任务同步的增量组件的详细信息，实时同步任务，任务模式为增量或者全量+增量才支持。具体介绍可以参考：[查询同步进度](https://support.huaweicloud.com/realtimesyn-drs/drs_10_0007.html)
- 支持的引擎：oracle-to-gaussdbv5，oracle-to-gaussdbv5ha，gaussdbv5，gaussdbv5-to-mysql，gaussdbv5-to-gaussdbv5ha，gaussdbv5ha，gaussdbv5ha-to-gaussdbv5，gaussdbv5-to-dws，gaussdbv5ha-to-dws，gaussdbv5-to-oracle，gaussdbv5ha-to-oracle，oracle-to-dws，oracle-to-mysql

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/increment-components-detail`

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
hcloud DRS ShowIncrementComponentsDetail/v5 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  update_time
    string    更新时间。
  increment_components_list.[N].type
    string    组件类型
    - capture：抓取
    - apply：回放
  increment_components_list.[N].status
    string    状态。
    - STOPPED：停止
    - STARTED：运行中
    - STOPPING：停止中
    - STARTING：启动中
  increment_components_list.[N].start_time
    string    启动时间
  increment_components_list.[N].start_point
    string    启动位点
  increment_components_list.[N].current_point
    string    当前位点
  increment_components_list.[N].resolution_time
    string    解析时间
  increment_components_list.[N].delay
    string    时延，单位：秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "increment_components_list": [
    {
      "current_point": "0;0|0",
      "delay": "2",
      "resolution_time": "2023-07-19T03:09:25Z",
      "start_point": "0;0|0",
      "start_time": "2023-07-19T03:09:25Z",
      "status": "STARTED",
      "type": "capture"
    },
    {
      "current_point": "0;0|0",
      "delay": "3",
      "resolution_time": "2023-07-19T03:09:25Z",
      "start_point": "-1",
      "start_time": "2023-07-19T03:09:25Z",
      "status": "STARTED",
      "type": "apply"
    }
  ],
  "update_time": "2023-07-19T03:09:25Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
