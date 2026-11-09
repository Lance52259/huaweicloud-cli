# CreatePlaybookRule

创建剧本规则

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/playbooks/versions/{{version_id}}/rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_id
    required    string    path    剧本版本ID
  --workspace_id
    required    string    path    工作空间ID
  --rule.conditions.[N].data.[N]
    optional    array<string>    body    条件表达式数据
  --rule.conditions.[N].detail
    optional    string    body    条件详情
  --rule.conditions.[N].name
    optional    string    body    条件名称
  --rule.cron
    optional    string    body    Cron 表达式（定时任务）。定时触发剧本必填
  --rule.end_time
    optional    string    body    定时结束时间。定时触发剧本必填
  --rule.end_type
    optional    string    body    **参数解释：**
    剧本结束执行类型
    - FOREVER 一直执行
    - CUSTOM 自定义结束时间
    
    **约束限制：**
    定时触发剧本必填
    **取值范围：**
    - FOREVER
    - CUSTOM
    
    **默认取值：**
    无
  --rule.execution_type
    optional    string    body    **参数解释：**
    执行队列类型
    - PARALLEL 新任务与之前任务并行
    - SERIAL_WAIT 不发起新任务
    
    **约束限制：**
    定时触发剧本必填
    **取值范围：**
    - PARALLEL
    - SERIAL_WAIT
    
    **默认取值：**
    无
  --rule.expression_type
    optional    string    body    **参数解释：**
    表达式类型
    - common  通用表达式
    
    **约束限制：**
    事件触发剧本必填
    **取值范围：**
    - common
    
    **默认取值：**
    common
  --rule.logics.[N]
    optional    array<string>    body    表达式类型。默认为common,事件触发剧本必填
  --rule.only_once
    optional    boolean    body    是否只执行一次。定时触发剧本必填
  --rule.repeat_range
    optional    string    body    执行时间段 2021-01-30T23:00:00Z+0800。定时触发剧本必填
  --rule.schedule_type
    optional    string    body    **参数解释：**
    定时重复类型(second--秒, hour--小时,day--天，week-周)。
    - second  秒
    - hour 小时
    - day 天
    - week 周
    
    **约束限制：**
    定时触发剧本必填
    **取值范围：**
    - second
    - hour
    - day
    - week
    
    **默认取值：**
    无
  --rule.start_time
    optional    string    body    定时开始时间。定时触发剧本必填
  --rule.start_type
    optional    string    body    **参数解释：**
    剧本开始执行类型
    - IMMEDIATELY 创建完成立即执行
    - CUSTOM 自定义执行时间
    
    **约束限制：**
    定时触发剧本必填
    **取值范围：**
    - IMMEDIATELY
    - CUSTOM
    
    **默认取值：**
    无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreatePlaybookRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreatePlaybookRule/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "rule": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "detail": "Funcion : XXX",
          "name": "logic1"
        }
      ],
      "cron": "*/5 * * * * ?",
      "end_time": "2021-01-30T23:00:00Z+0800",
      "end_type": "FOREVER",
      "execution_type": "PARALLEL",
      "expression_type": "common",
      "logics": [
        {}
      ],
      "only_once": false,
      "repeat_range": "2021-01-30T23:00:00Z+0800~2021-01-30T23:00:00Z+0800",
      "schedule_type": "second",
      "start_time": "2021-01-30T23:00:00Z+0800",
      "start_type": "IMMEDIATELY"
    }
  },
  "path": {
    "project_id": "value",
    "version_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreatePlaybookRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  data.id
    string    规则ID
  data.project_id
    string    项目ID
  data.rule
    string    触发规则
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "data": {
    "id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "project_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
    "rule": "{\"expression_type\":\"common\",\"conditions\":[{\"name\":\"condition_0\",\"data\":[\"ref_order_id\",\"==\",\"123\"],\"detail\":\"123\"}],\"logics\":[\"condition_0\"]}"
  },
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
