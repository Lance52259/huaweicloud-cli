# BatchAssociateKeypair

给指定的虚拟机批量绑定新的SSH密钥对。

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/keypairs/batch-associate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --batch_keypairs.[N].keypair_name
    required    string    body    SSH密钥对的名称
  --batch_keypairs.[N].server.id
    required    string    body    需要绑定(替换或重置)SSH密钥对的虚拟机id
  --batch_keypairs.[N].server.auth.key
    optional    string    body    - type为枚举值password时，key表示密码；
    - type为枚举值keypair时，key表示私钥；
  --batch_keypairs.[N].server.auth.type
    optional    string    body    取值为枚举类型。password或keypair。
  --batch_keypairs.[N].server.disable_password
    optional    boolean    body    - true：禁用虚拟机的ssh登录。
    - false：不禁用虚拟机的ssh登录。
  --batch_keypairs.[N].server.port
    optional    integer    body    SSH监听端口。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KPS BatchAssociateKeypair --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KPS BatchAssociateKeypair --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "batch_keypairs": [
      {
        "keypair_name": "string",
        "server": {
          "auth": {
            "key": "string",
            "type": "password"
          },
          "disable_password": true,
          "id": "string",
          "port": 22
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KPS BatchAssociateKeypair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  tasks.[N].task_id
    string    任务下发成功返回的ID。
  tasks.[N].server_id
    string    绑定的虚拟机id。
  tasks.[N].status
    string    任务下发的状态。SUCCESS或FAILED。
  tasks.[N].error_code
    string    任务下发失败返回的错误码。
  tasks.[N].error_msg
    string    任务下发失败返回的错误信息。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "tasks": [
    {
      "server_id": "xxx",
      "status": "SUCCESS",
      "task_id": "xxx"
    },
    {
      "error_code": "xxxx",
      "error_msg": "xxxx",
      "server_id": "xxx",
      "status": "Failed"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "KPS.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
