# StartInstanceRestartAction

重启数据库实例。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST 03 /v3/{{project_id}}/instances/{{instance_id}}/action`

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
  --restart.delay
    optional    boolean    body    是否在可维护时间段内重启。
  --restart.forcible
    optional    boolean    body    是否强制重启, 强制重启会导致数据库服务中未提交的事务强制中断。
  --restart.restart_policy.period.[N]
    optional    array<string>    body    重启周期配置，在重启周期内的可维护时间窗进行重启，时区为UTC，取值范围：
    begin: 每月的第一天
    middle：每月的15号
    end：每月的最后一天
    空列表，表示该功能关闭。
  --restart.restart_policy.utc_offset
    optional    string    body    所在时区相较于UTC时间的偏移量，取值范围：格式必须为+hh:mm，或者-hh:mm，例如+08:00。
  --restart.restart_server
    optional    boolean    body    是否重启虚拟机。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS StartInstanceRestartAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS StartInstanceRestartAction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "restart": {
      "delay": true,
      "forcible": true,
      "restart_policy": {
        "period": [
          {}
        ],
        "utc_offset": "value"
      },
      "restart_server": true
    }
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
hcloud RDS StartInstanceRestartAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "04efe8e2-9255-44ae-a98b-d87cae411890"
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
