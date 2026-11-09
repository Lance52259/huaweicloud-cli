# RestoreBackup

恢复备份数据

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/backups/{{backup_id}}/restore`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    备份id
  --restore.details.destination_path
    optional    string    body    目的路径
  --restore.mappings.[N].backup_id
    optional    string    body    卷备份ID，可以通过控制台查看云服务器备份详情中磁盘级备份的ID；或“查询指定备份”接口，获取备份中children内的磁盘级备份的ID。
  --restore.mappings.[N].volume_id
    optional    string    body    待恢复目标卷ID
  --restore.power_on
    optional    boolean    body    恢复后是否开始，默认开机。
  --restore.resource_id
    optional    string    body    待恢复的目标资源ID
  --restore.server_id
    optional    string    body    恢复的目标虚拟机ID（整机恢复时必填）
  --restore.volume_id
    optional    string    body    恢复的目标卷ID（卷恢复时必填）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR RestoreBackup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR RestoreBackup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "restore": {
      "details": {
        "destination_path": "string"
      },
      "mappings": [
        {
          "backup_id": "string",
          "volume_id": "string"
        }
      ],
      "power_on": true,
      "resource_id": "string",
      "server_id": "string",
      "volume_id": "string"
    }
  },
  "path": {
    "backup_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR RestoreBackup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
