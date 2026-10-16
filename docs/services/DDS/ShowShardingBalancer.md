# ShowShardingBalancer

查询集群均衡设置。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/balancer`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
```

## 请求示例

```bash
hcloud DDS ShowShardingBalancer --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_open
    boolean    集群均衡是否打开。
  active_window.start_time
    string    活动时间窗开始时间。
  active_window.stop_time
    string    活动时间窗结束时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active_window": {
    "start_time": "01:00",
    "stop_time": "03:00"
  },
  "is_open": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
