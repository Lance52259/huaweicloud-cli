# SetRuleRestriction

设置管控规则。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/app-center/app-rules/actions/set-rule-restriction`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_restrict_rule_switch
    required    boolean    body    应用管控开关，false：关闭，true：打开
  --app_control_mode
    optional    integer    body    应用管控方式，0：禁止列表应用程序运行
  --app_force_kill_proc_switch
    optional    boolean    body    强制kill应用开关，false：关闭，true：打开
  --app_periodic_interval
    optional    integer    body    周期性监控间隔时间，单位分钟
  --app_periodic_switch
    optional    boolean    body    周期性监控开关，false：关闭，true：打开
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace SetRuleRestriction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace SetRuleRestriction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_control_mode": 0,
    "app_force_kill_proc_switch": true,
    "app_periodic_interval": 5,
    "app_periodic_switch": false,
    "app_restrict_rule_switch": false
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace SetRuleRestriction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
