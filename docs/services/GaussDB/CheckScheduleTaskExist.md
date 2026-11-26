# CheckScheduleTaskExist

查询目标实例在任务中心是否有相同的类型的定时任务。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/schedule-tasks/exist`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --schedule_type
    required    string    body    **参数解释**：
    定时任务类型。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
      - PROXY_VERSION_UPGRADE：表示升级数据库代理的内核小版本。
      - VERSION_UPGRADE：表示升级实例的内核小版本。
      - RESIZE_FLAVOR：表示实例规格变更。
      - REBOOT_NODE：表示重启节点。
      - REBOOT_INSTANCE：表示重启实例。
    
    **默认取值**：
      不涉及。
  --proxy_id
    optional    string    body    **参数解释**：
    数据库代理ID。
    获取方法请参见[查询数据库代理信息列表](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlProxyList.html)。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    不涉及。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB CheckScheduleTaskExist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CheckScheduleTaskExist --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "proxy_id": "value",
    "schedule_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB CheckScheduleTaskExist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "exist": true,
  "scheduled_tasks": [
    {
      "create_time": 1779955044142,
      "end_time": 1780005600000,
      "instance_id": "61a4ea66210545909d74a05c27a7179ein07",
      "project_id": "619d3e78f61b4be68bc5aa0b59edcf7b",
      "proxy_id": null,
      "proxy_name": null,
      "start_time": 1779991200000,
      "task_id": "1d19619a68b047b08c82b2d57dfb907b",
      "task_name": "REBOOT_NODE",
      "task_status": "Pending"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
