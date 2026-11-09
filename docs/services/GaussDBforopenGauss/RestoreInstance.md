# RestoreInstance

备份恢复到当前实例

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/recovery`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言 Default:en-us;Enum:zh-cn,en-us;
  --source.instance_id
    required    string    body    实例ID
  --source.type
    required    string    body    恢复备份类型：backup，timestamp，different
  --target.instance_id
    required    string    body    实例ID
  --source.backup_id
    optional    string    body    用于恢复的备份ID。
  --source.restore_time
    optional    string    body    UTC时间，时间戳
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss RestoreInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss RestoreInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "source": {
      "backup_id": "8f643d252d834a4c916b2db4322f99552734br14",
      "instance_id": "e73893ef73754465a8bd2e0857bbf13ein14",
      "restore_time": 1684133936848,
      "type": "backup"
    },
    "target": {
      "instance_id": "e73893ef73754465a8bd2e0857bbf13ein14"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss RestoreInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    恢复当前实例的任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "dff1d289-4d03-4942-8b9f-463ea07c000d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
