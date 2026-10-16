# BatchCreateAgentInvocations

批量创建Agent任务

- 云服务：CES（CES）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/agent-invocations/batch-create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --invocation_type
    required    string    body    **参数解释**:
    任务类型
    **取值范围**:
    - INSTALL：安装
    - UPDATE：升级
    - ROLLBACK：回滚
    - RETRY：重试
    - SET_REMOTE_INSTALLER：设置远程安装主机
    - REMOTE_INSTALL：执行远程安装
  --instance_ids.[N]
    optional    array<string>    body    **参数解释**:
    主机id列表（INSTALL和UPDATE时必须）
    **取值范围**:
    数组长度范围为[1,100]
  --invocation_ids.[N]
    optional    array<string>    body    **参数解释**:
    任务ID列表（ROLLBACK和RETRY时必须）
    **取值范围**:
    数组长度范围为[1,100]
  --invocation_target
    optional    string    body    **参数解释**:
    任务对象，目前仅支持telescope
    **取值范围**:
    - telescope：主机监控插件telescope
  --origin
    optional    string    body    **参数解释**:
    Agent任务接口调用源
    **取值范围**:
    - CES: 由Console调用
    - APICOM_BMS: 由裸金属服务器调用
    - ADMIN_SERVER: 由运维平台调用
  --remote_install_meta.[N].instance_name
    optional    string    body    **参数解释**:
    被远程安装的主机名称
    **取值范围**:
    数组长度范围为[1,128]
  --remote_install_meta.[N].password
    optional    string    body    **参数解释**:
    被远程安装的主机的登录密码
    **取值范围**:
    数组长度范围为[1,3000]
  --remote_install_meta.[N].port
    optional    string    body    **参数解释**:
    被远程安装的主机的登录端口
    **取值范围**:
    数组长度范围为[1,5]
  --remote_install_meta.[N].remote_ip
    optional    string    body    **参数解释**:
    被远程安装的主机IP
    **取值范围**:
    仅由数字(0-9)和小数点(.)组成的字符串，字符串长度为[1,15]
  --remote_install_meta.[N].remote_use_pem
    optional    boolean    body    **参数解释**:
    被远程安装的主机远程连接是否采用密钥方式（false时为密码方式）
    **取值范围**:
    - false: 密码方式
    - true: 密钥方式
  --remote_install_meta.[N].user_name
    optional    string    body    **参数解释**:
    被远程安装的主机的登录用户名
    **取值范围**:
    数组长度范围为[1,16]
  --version
    optional    string    body    **参数解释**:
    版本号
    **取值范围**:
    数组长度范围为[0,64]
  --version_type
    optional    string    body    **参数解释**:
    插件升级时需要选择升级“基础版本”还是“增强版本”
    **取值范围**:
    - BASIC_VERSION: 升级成基础版本
    - ADVANCE_VERSION: 升级成增强版本
```

## 请求示例

1. 执行 `hcloud CES BatchCreateAgentInvocations/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES BatchCreateAgentInvocations/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "invocation_ids": [
      {}
    ],
    "invocation_target": "value",
    "invocation_type": "value",
    "origin": "value",
    "remote_install_meta": [
      {
        "instance_name": "value",
        "password": "value",
        "port": "value",
        "remote_ip": "value",
        "remote_use_pem": true,
        "user_name": "value"
      }
    ],
    "version": "value",
    "version_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CES BatchCreateAgentInvocations/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  invocations.[N].instance_id
    string    **参数解释**:
    机器id
    **取值范围**:
    1到64个字符的字符串，且只包含字母、数字和连字符
  invocations.[N].invocation_id
    string    **参数解释**:
    任务id
    **取值范围**:
    1到64个字符的字符串，且只包含字母、数字和连字符
  invocations.[N].ret_status
    string    **参数解释**:
    任务结果, successful成功，error失败
    **取值范围**:
    - successful: 成功
    - error: 失败
  invocations.[N].error_code
    string    **参数解释**:
    错误码
    **取值范围**:
    以"invocationmgr."开头且后跟4位数字的完整字符串
  invocations.[N].error_msg
    string    **参数解释**:
    错误信息
    **取值范围**:
    数组长度范围为[1,128]
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "instance_id": "instancexxx001",
    "ret_status": "successful"
  },
  {
    "error_msg": "do not meet the installation conditions",
    "instance_id": "instancexxx002",
    "ret_status": "error"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "taskmgr.0005",
  "error_msg": "Some content in message body is not correct."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "taskmgr.0003",
  "error_msg": "Authentication fails or the authentication information is not provided"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "taskmgr.0007",
  "error_msg": "The authentication information is incorrect or the service invoker does not have sufficient rights."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "taskmgr.0001",
  "error_msg": "Internal service error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
