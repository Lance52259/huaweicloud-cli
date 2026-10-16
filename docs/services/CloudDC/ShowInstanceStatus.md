# ShowInstanceStatus

查询实例状态

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    imetal instance id
```

## 请求示例

```bash
hcloud CloudDC ShowInstanceStatus --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  state
    string    **参数解释**：
    实例状态
    **约束限制**：
    不涉及
    **取值范围**：
    - pending：实例正在启动（分配资源/启动操作系统）
    - running：实例正常运行（可接受SSH/RDP连接）
    - stopped： 实例已完全关闭（存储卷保留）
    - shutting-down：实例正在终止（删除流程中）
    - terminated：实例已终止（资源完全删除，不可恢复）
    - error：实例处于异常状态（资源未完全删除）
    
    ```mermaid
    stateDiagram-v2
        [*] --> pending: CreateInstance
        pending --> running: CreateInstance Succeed
        pending --> shutting_down: DeleteInstance
        running --> stopped: PowerOff/PowerReboot
        stopped --> running: PowerOn/Provision Succeed
        stopped --> stopped: ChangePassword
        pending --> error: CreateInstance Failed
        stopped --> error: Provision Failed
        error --> running: Retry Provision Succeed
        stopped --> shutting_down: DeleteInstance
        error --> shutting_down: Retry DeleteInstance
        shutting_down --> error: DeleteInstance Failed
        shutting_down --> terminated: DeleteInstance Succeed
    ```
    
    **默认取值**：
    不涉及
  operation_state
    string    **参数解释**: 
    操作状态
    **约束限制**: 
    不涉及
    **取值范围**: 
    - install-processing: 安装OS中
    - install-succeed: 安装OS成功
    - install-failed: 安装OS失败
    - reinstall-processing: 重装OS中
    - reinstall-succeed: 重装OS成功
    - reinstall-failed: 重装OS失败
    - switch-install-processing: 切换OS中
    - switch-install-succeed: 切换OS成功
    - switch-install-failed: 切换OS失败
    - modify-ip-processing: 修改IP地址中
    - modify-ip-succeed: 修改IP地址成功
    - modify-ip-failed: 修改IP地址失败
    - uninstall-processing: 卸载OS中
    - uninstall-succeed: 卸载OS成功
    - uninstall-failed: 卸载OS失败
    
    **默认取值**: 
    不涉及
  error.error_code
    string    错误码
  error.error_msg
    string    错误描述
  error.error_type
    string    错误类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "error_code": "iMetal.00004000",
    "error_msg": "error message",
    "error_type": "create_instance_error"
  },
  "operation_state": "install-processing",
  "state": "pending"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
