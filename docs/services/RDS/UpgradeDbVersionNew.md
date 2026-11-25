# UpgradeDbVersionNew

对实例进行小版本升级。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/db-upgrade`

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
  --support_rollback
    optional    boolean    body    **参数解释**：
    是否支持升级成功后能够回滚。
    
    **约束限制**：
    该配置仅对RDS for MySQL 8.0 和5.7实例生效。
    
    **取值范围**：
    - true：支持小版本升级成功后回滚，小版本升级时长会增加。升级完成后实例会进入观察状态，期间数据库可以正常读写。如果确认无误，需要确认完成。如果出现问题，可以回滚，恢复到原始小版本。
    - false：小版本升级后不支持回滚。
    
    **默认取值**：
    false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS UpgradeDbVersionNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpgradeDbVersionNew --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "is_delayed": true,
    "second_switch": true,
    "support_rollback": true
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
hcloud RDS UpgradeDbVersionNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
