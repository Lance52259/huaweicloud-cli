# BatchStopInstance

批量关闭边缘实例。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST 02 /v1/cloudservers/action`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --os-stop.servers.[N].id
    optional    string    body    对象ID，uuid。
  --os-stop.type
    optional    string    body    关机类型，默认为SOFT。
    
    取值范围：
    - SOFT：普通关机。
    - HARD：强制关机。
```

## 请求示例

```bash
hcloud IEC BatchStopInstance --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobs.[N].job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "job_id": "3c35a99c76a887cc0176ae2fd3b33666"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
