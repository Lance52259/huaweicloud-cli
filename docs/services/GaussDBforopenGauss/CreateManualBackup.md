# CreateManualBackup

创建手动备份。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/backups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    body    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --name
    required    string    body    备份名称，不可重复，4~64个字符，必须以英文字母开头，区分大小写，可以包含英文字母、数字、中划线或者下划线，不能包含其他特殊字符。
  --description
    optional    string    body    备份描述，不能包含>!<"&'=特殊字符，不大于256个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss CreateManualBackup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss CreateManualBackup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "",
    "instance_id": "ef25188419f941309882d2986b2210b9in14",
    "name": "backup-1"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss CreateManualBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  backup.id
    string    备份ID。
  backup.name
    string    备份名称。
  backup.description
    string    备份描述。
  backup.begin_time
    string    备份开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  backup.status
    string    备份状态，取值：
    
    - BUILDING: 备份中。
    - COMPLETED: 备份完成。
    - FAILED：备份失败。
    - DELETING：备份删除中。
  backup.type
    string    备份类型，取值：
    - “manual”: 手动全量备份
  backup.instance_id
    string    **参数解释**:
    实例ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  job_id
    string    任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "backup": {
    "begin_time": "2016-09-12T01:17:05",
    "databases": [
      {
        "name": "db1"
      }
    ],
    "description": "This is a description",
    "id": "2f4ddb93-b901-4b08-93d8-1d2e472f30fe",
    "instance_id": "d8e6ca5a624745bcb546a227aa3ae1cfin04",
    "name": "backupDemo",
    "status": "BUILDING",
    "type": "manual"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
