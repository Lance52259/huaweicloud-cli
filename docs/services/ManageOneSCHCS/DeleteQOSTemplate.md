# DeleteQOSTemplate

删除QoS规格。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`DELETE /rest/orchestration/v3.0/fcvpc/qostemplates/{{qos_template_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --qos_template_id
    required    string    path    QoS规格ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS DeleteQOSTemplate --cli-profile=profileName --qos_template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
