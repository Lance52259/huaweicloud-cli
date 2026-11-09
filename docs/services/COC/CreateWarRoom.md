# CreateWarRoom

创建租户区WarRoom。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/external/warrooms`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_id_list.[N]
    required    array<string>    body    影响应用id
  --enterprise_project_id
    required    string    body    企业项目id
  --incident_number
    required    string    body    事件单号
  --schedule_group.[N].role_id
    required    string    body    角色id
  --schedule_group.[N].scene_id
    required    string    body    场景id
  --war_room_admin
    required    string    body    WarRoom管理员
  --war_room_name
    required    string    body    WarRoom名称
  --application_names.[N]
    optional    array<string>    body    应用名称列表
  --description
    optional    string    body    WarRoom描述
  --notification_modes.[N]
    optional    array<string>    body    发送通知的方式。
     - 1: 短信
     - 2: 企业微信
     - 3: 钉钉
     - 4: 飞书
     - 5: 电话
  --notification_type
    optional    string    body    创建群组方式
  --participant.[N]
    optional    array<string>    body    参与者
  --region_code_list.[N]
    optional    array<string>    body    区域id
  --region_names.[N]
    optional    array<string>    body    region名称列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateWarRoom --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateWarRoom --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "application_id_list": [
      {}
    ],
    "application_names": [
      {}
    ],
    "description": "问题快速恢复",
    "enterprise_project_id": "string",
    "incident_number": 360243622,
    "notification_modes": [
      {}
    ],
    "notification_type": "string",
    "participant": [
      {}
    ],
    "region_code_list": [
      {}
    ],
    "region_names": [
      {}
    ],
    "schedule_group": [
      {
        "role_id": "string",
        "scene_id": "string"
      }
    ],
    "war_room_admin": "string",
    "war_room_name": "紧急作战室"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateWarRoom --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data
    string    WarRoom id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
