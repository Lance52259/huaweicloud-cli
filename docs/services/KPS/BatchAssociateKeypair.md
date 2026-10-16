# BatchAssociateKeypair

给指定的虚拟机批量绑定新的SSH密钥对。

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/keypairs/batch-associate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud KPS BatchAssociateKeypair --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KPS BatchAssociateKeypair --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "batch_keypairs": [
      {
        "keypair_name": "value",
        "server": {
          "auth": {
            "key": "value",
            "type": "value"
          },
          "disable_password": true,
          "id": "value",
          "port": 1
        }
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud KPS BatchAssociateKeypair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
