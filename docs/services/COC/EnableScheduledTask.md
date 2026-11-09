# EnableScheduledTask

根据ID启用定时运维任务。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/schedule/task/{{task_id}}/enable`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --task_id
    required    string    path    ID of ScheduledTask
  --ticket_infos.[N].scope_id
    optional    string    body    region id
  --ticket_infos.[N].target_id
    optional    string    body    四号单关联的应用id
  --ticket_infos.[N].ticket_id
    optional    string    body    四号单id
  --ticket_infos.[N].ticket_type
    optional    string    body    四号单类型，可选CHANGE/INCIDENT/ALARM/WARROOM
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC EnableScheduledTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC EnableScheduledTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ticket_infos": [
      {
        "scope_id": "cn-north-7",
        "target_id": "64db3cb747c26529355eb32f",
        "ticket_id": "CM202405221739540119523656",
        "ticket_type": "CHANGE"
      }
    ]
  },
  "path": {
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC EnableScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    响应数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
