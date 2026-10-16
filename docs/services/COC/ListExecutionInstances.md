# ListExecutionInstances

查询工单步骤批次实例，如脚本分批操作里的ECS实例。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/executions/instances`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --execution_step_id
    optional    string    query    工单步骤id
  --limit
    optional    integer    query    每页显示的条目数量
  --offset
    optional    integer    query    从offset指定的下一条数据开始查询
```

## 请求示例

```bash
hcloud COC ListExecutionInstances --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误信息
  data.[N].id
    integer    批次执行实例id
  data.[N].execution_instance_id
    string    工单实例id
  data.[N].execution_step_id
    string    工单步骤id
  data.[N].start_time
    integer    实例执行开始时间
  data.[N].end_time
    integer    实例执行结束时间
  data.[N].status
    string    实例执行状态
  data.[N].message
    string    实例执行信息
  data.[N].properties.{*}
    string    map形式记录批次里的实例信息，
    如分批执行脚本，则记录批次里的实例信息
    如循环分批调用API，则记录调用api的参数以及调用结果
    
    {
    "agent_id": "c30c90ac18124a4490ce49aac552797f",
    "fixed_ip": "192.168.1.228",
    "resource_name": "ecs-中文-test",
    "region_id": "cn-north-7",
    "provider": "ecs",
    "region_id": "cn-north-7",
    "resource_id": "25aaed31-80f1-4976-8b38-78fd8eea7c8c",
    "type": "cloudservers"
    }
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "string"
  ],
  "error_code": "string",
  "error_msg": "string",
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
