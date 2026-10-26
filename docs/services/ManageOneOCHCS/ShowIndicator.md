# ShowIndicator

获取监控指标

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/performance/v1/mgr-svc/indicators`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N]
    required    array<integer>    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowIndicator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowIndicator --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json

```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowIndicator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "281479271743489": {
      "alarm_desc_en_us": null,
      "alarm_desc_zh_cn": null,
      "alarm_id": null,
      "data_type": "decimal",
      "data_unit": "%",
      "en_us": "NE CPU Usage",
      "group_en_us": "Device KPI",
      "group_zh_cn": "",
      "kpi": 1,
      "tag": "deviceBasic",
      "zh_cn": ""
    }
  },
  "error_code": 0,
  "error_msg": "Successful.",
  "status_code": 200
}
```

## 常见错误码

该云服务暂无内置错误码数据。
