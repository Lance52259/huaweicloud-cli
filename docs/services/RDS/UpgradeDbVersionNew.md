# UpgradeDbVersionNew

对实例进行小版本升级。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/db-upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --is_delayed
    optional    boolean    body    是否延迟至可维护时间段内升级。
    取值范围：
    - true：延迟升级。表示实例将在设置的可维护时间段内升级。
    - false：立即升级，默认该方式。
  --second_switch
    optional    boolean    body    设置仅对RDS for MySQL数据库实例（主备）生效。主备实例升级过程中，备机升级成功后，会触发主备倒换继续升级主机，主机升级完成后，若主备可用区不同则触发第二次倒换，保证可用区不变。若主备可用区相同，该选项无效。
    取值范围：
    - true：默认该方式。表示升级过程中会进行二次倒换保证主备实例可用区不变。
    - false：升级过程中不进行第二次主备倒换，适合对主备所在可用区不敏感，对业务连续性敏感的客户。
```

## 请求示例

1. 执行 `hcloud RDS UpgradeDbVersionNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpgradeDbVersionNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_delayed": true,
    "second_switch": true
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpgradeDbVersionNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "e7a7535b-eb9b-45ac-a83a-020dc5016d94"
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
