# UpdateBandwidthPolicy

当迁移任务未执行完成时，修改迁移任务的流量控制策略。

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/tasks/{{task_id}}/bandwidth-policy`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    integer    path    任务ID。
  --bandwidth_policy.[N].end
    required    string    body    流量控制结束时间，格式为“hh:mm”。例如“12:03”表示12时03分。
  --bandwidth_policy.[N].max_bandwidth
    required    integer    body    时段内允许的最大流量带宽，单位Byte/s，取值范围为>= 1048576Byte/s（相当于1MB/s）且<=209715200Byte/s（相当于200MB/s）。
  --bandwidth_policy.[N].start
    required    string    body    流量控制开始时间，格式为“hh:mm”。例如“12:03”表示12时03分。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OMS UpdateBandwidthPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS UpdateBandwidthPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bandwidth_policy": [
      {
        "end": "23:59",
        "max_bandwidth": 5242880,
        "start": "00:00"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "task_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OMS UpdateBandwidthPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
