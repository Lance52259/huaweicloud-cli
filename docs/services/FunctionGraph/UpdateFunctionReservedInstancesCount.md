# UpdateFunctionReservedInstancesCount

修改函数预留实例数量。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/fgs/functions/{{function_urn}}/reservedinstances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    required    string    path    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --count
    required    integer    body    预留实例个数
  --idle_mode
    optional    boolean    body    是否开启闲置模式配置
  --tactics_config.cron_configs.[N].count
    optional    integer    body    拉起预留实例个数
  --tactics_config.cron_configs.[N].cron
    optional    string    body    定时表达式
  --tactics_config.cron_configs.[N].expired_time
    optional    integer    body    失效时间戳
  --tactics_config.cron_configs.[N].name
    optional    string    body    定时配置名称
  --tactics_config.cron_configs.[N].start_time
    optional    integer    body    开始时间戳
  --tactics_config.metric_configs.[N].min
    optional    integer    body    流量最小值
  --tactics_config.metric_configs.[N].name
    optional    string    body    流量配置名称
  --tactics_config.metric_configs.[N].threshold
    optional    integer    body    流量阈值
  --tactics_config.metric_configs.[N].type
    optional    string    body    流量配置类型，当前只支持预留实例使用率一种类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph UpdateFunctionReservedInstancesCount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph UpdateFunctionReservedInstancesCount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "count": 2,
    "idle_mode": true,
    "tactics_config": {
      "cron_configs": [
        {
          "count": 0,
          "cron": "string",
          "expired_time": 1737685526,
          "name": "string",
          "start_time": 1706149526
        }
      ],
      "metric_configs": [
        {
          "min": 0,
          "name": "string",
          "threshold": 90,
          "type": "Concurrency"
        }
      ]
    }
  },
  "path": {
    "function_urn": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph UpdateFunctionReservedInstancesCount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    预留实例个数
  idle_mode
    boolean    是否开启闲置模式配置
  tactics_config.cron_configs.[N].name
    string    定时配置名称
  tactics_config.cron_configs.[N].cron
    string    定时表达式
  tactics_config.cron_configs.[N].count
    integer    拉起预留实例个数
  tactics_config.cron_configs.[N].start_time
    integer    开始时间戳
  tactics_config.cron_configs.[N].expired_time
    integer    失效时间戳
  tactics_config.metric_configs.[N].name
    string    流量配置名称
  tactics_config.metric_configs.[N].type
    string    流量配置类型，当前只支持预留实例使用率一种类型
  tactics_config.metric_configs.[N].threshold
    integer    流量阈值
  tactics_config.metric_configs.[N].min
    integer    流量最小值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
