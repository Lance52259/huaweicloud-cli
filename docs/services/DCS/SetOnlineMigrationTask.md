# SetOnlineMigrationTask

配置在线数据迁移任务。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/migration/{{task_id}}/task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    在线迁移任务ID。
  --migration_method
    required    string    body    迁移方式，包括全量迁移和增量迁移两种类型。
    - 全量迁移：该模式为Redis的一次性迁移，适用于可中断业务的迁移场景。
      全量迁移过程中，如果源Redis有数据更新，这部分更新数据不会被迁移到目标Redis。
    - 增量迁移：该模式为Redis的持续性迁移，适用于对业务中断敏感的迁移场景。
      增量迁移阶段通过解析日志等技术， 持续保持源Redis和目标端Redis的数据一致。
    取值范围：
    - full_amount_migration：表示全量迁移。
    - incremental_migration：表示增量迁移。
  --resume_mode
    required    string    body    自动重连，根据参数决定是否自动重连。
    自动重连模式在遇到网络等异常情况时，会无限自动重试。
    自动重连模式在无法进行增量同步时，会触发全量同步，增加带宽占用，请谨慎选择。
    取值范围：
    - auto：自动重连。
    - manual：手动重连。
  --bandwidth_limit_mb
    optional    string    body    带宽限制，当迁移方式为增量迁移时，为保证业务正常运行，您可以启用带宽限制功能，当数据同步速度达到带宽限制时，将限制同步速度的继续增长。 -限制为MB/s -取值范围：1-10,241(大于0小于10,241的整数)
  --source_instance.addrs
    optional    string    body    Redis实例地址。（Redis类型为自建Redis时必须填写）。
  --source_instance.id
    optional    string    body    Redis实例ID。（Redis类型为云服务Redis时必须填写）
  --source_instance.password
    optional    string    body    Redis密码，如果设置了密码，则必须填写。
  --target_instance.addrs
    optional    string    body    Redis实例地址。（Redis类型为自建Redis时必须填写）。
  --target_instance.id
    optional    string    body    Redis实例ID。（Redis类型为云服务Redis时必须填写）
  --target_instance.password
    optional    string    body    Redis密码，如果设置了密码，则必须填写。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS SetOnlineMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS SetOnlineMigrationTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "bandwidth_limit_mb": 5,
    "migration_method": "full_amount_migration",
    "resume_mode": "auto",
    "source_instance": {
      "addrs": "192.168.69.111:6379",
      "id": "b9adffff-bf37-46c5-8648-7d4be47bef42",
      "password": "xxxxxx"
    },
    "target_instance": {
      "addrs": "192.168.69.111:6379",
      "id": "b9adffff-bf37-46c5-8648-7d4be47bef42",
      "password": "xxxxxx"
    }
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS SetOnlineMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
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
  "id": "90754308-a156-406f-a837-8f852f38a646",
  "name": "dcs-migration-1db7",
  "status": "FULLMIGRATING"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
