# CreateMigrationTask

创建数据迁移任务。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/migration-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --migration_method
    required    string    body    迁移方式，包括全量迁移和增量迁移两种类型。
    取值范围：
    - full_amount_migration：表示全量迁移。
    - incremental_migration：表示增量迁移。
  --migration_type
    required    string    body    迁移任务类型,包括备份文件导入和在线迁移两种类型。
    取值范围：
    - backupfile_import：表示备份文件导入
    - online_migration：表示在线迁移。
  --target_instance.id
    required    string    body    Redis实例ID（target_instance信息中必须填写）。
  --task_name
    required    string    body    迁移任务名称。
  --backup_files.backup_id
    optional    string    body    备份记录ID，数据来源为备份记录时必须填写
  --backup_files.bucket_name
    optional    string    body    OBS桶名。
  --backup_files.file_source
    optional    string    body    数据来源，当前仅支持OBS桶方式，取值为：self_build_obs。
  --backup_files.files.[N].file_name
    optional    string    body    备份文件名。
  --backup_files.files.[N].size
    optional    string    body    文件大小（单位：Byte）。
  --backup_files.files.[N].update_at
    optional    string    body    文件最后修改时间（格式YYYY-MM-DD HH:MM:SS）。
  --description
    optional    string    body    迁移任务描述。
  --network_type
    optional    string    body    迁移任务类型为在线迁移时，表示源Redis和目标Redis联通的网络类型，包括vpc和vpn两种类型。
  --source_instance.addrs
    optional    string    body    Redis实例名称(source_instance信息中填写)。
  --source_instance.db
    optional    string    body    Redis数据库。
  --source_instance.id
    optional    string    body    Redis实例ID。
  --source_instance.ip
    optional    string    body    Redis IP地址。
  --source_instance.name
    optional    string    body    Redis名称。
  --source_instance.password
    optional    string    body    Redis密码，如果设置了密码，则必须填写。
  --source_instance.port
    optional    string    body    Redis端口。
  --source_instance.proxy_multi_db
    optional    boolean    body    proxy实例是否开启了多DB。
  --source_instance.task_status
    optional    string    body    任务状态。
  --target_instance.addrs
    optional    string    body    Redis实例地址。
  --target_instance.db
    optional    string    body    Redis数据库。
  --target_instance.ip
    optional    string    body    Redis IP地址。
  --target_instance.name
    optional    string    body    Redis实例名称(target_instance信息中填写)。
  --target_instance.password
    optional    string    body    Redis密码，如果设置了密码，则必须填写。
  --target_instance.port
    optional    string    body    Redis端口。
  --target_instance.proxy_multi_db
    optional    boolean    body    proxy实例是否开启了多DB。
  --target_instance.task_status
    optional    string    body    任务状态。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS CreateMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateMigrationTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_files": {
      "backup_id": "string",
      "bucket_name": "string",
      "file_source": "self_build_obs",
      "files": [
        {
          "file_name": "string",
          "size": "string",
          "update_at": "string"
        }
      ]
    },
    "description": "创建数据迁移任务",
    "migration_method": "full_amount_migration",
    "migration_type": "online_migration",
    "network_type": "vpc",
    "source_instance": {
      "addrs": "172.16.0.116:6379",
      "db": "string",
      "id": "string",
      "ip": "string",
      "name": "string",
      "password": "xxxxxx",
      "port": "string",
      "proxy_multi_db": true,
      "task_status": "string"
    },
    "target_instance": {
      "addrs": "string",
      "db": "string",
      "id": "4cd5dbb8-aacd-4603-b817-3e97d48c7a20",
      "ip": "string",
      "name": "dcs-cdrc",
      "password": "xxxxxx",
      "port": "string",
      "proxy_multi_db": true,
      "task_status": "string"
    },
    "task_name": "dcs-migration"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS CreateMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    迁移任务ID。
  name
    string    迁移任务名称。
  status
    string    迁移任务状态，这个字段的值包括：SUCCESS, FAILED, MIGRATING，TERMINATED
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "8aa6999e71cb638b0171f485f5266ef0",
  "name": "dcs-test",
  "status": "MIGRATING"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
