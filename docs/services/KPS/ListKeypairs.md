# ListKeypairs

查询SSH密钥对列表

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/keypairs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    string    query    每页返回的个数。
    默认值：50。
  --marker
    optional    string    query    分页查询起始的资源id，为空时为查询第一页
```

## 请求示例

```bash
hcloud KPS ListKeypairs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keypairs.[N].keypair.name
    string    SSH密钥对的名称
  keypairs.[N].keypair.type
    string    SSH密钥对的类型，值为“ssh”或“x509”
  keypairs.[N].keypair.scope
    string    租户级或者用户级。domain或user。
  keypairs.[N].keypair.public_key
    string    SSH密钥对对应的publicKey信息
  keypairs.[N].keypair.fingerprint
    string    SSH密钥对应指纹信息
  keypairs.[N].keypair.is_key_protection
    boolean    是否托管密钥
  keypairs.[N].keypair.frozen_state
    string    冻结状态
    - 0：正常状态
    - 1：普通冻结
    - 2：公安冻结
    - 3：普通冻结及公安冻结
    - 4：违规冻结
    - 5：普通冻结及违规冻结
    - 6：公安冻结及违规冻结
    - 7：普通冻结、公安冻结及违规冻结
    - 8：未实名认证冻结
    - 9：普通冻结及未实名认证冻结
    - 10：公安冻结及未实名认证冻结
  page_info.next_marker
    string    返回下一页的查询地址
  page_info.previous_marker
    string    返回上一页的查询地址
  page_info.current_count
    integer    返回条目数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keypairs": [
    {
      "keypair": {
        "fingerprint": "65:ca:87:0a:16:86:59:ea:57:ea:18:37:58:e2:04:b0",
        "frozen_state": 0,
        "is_key_protection": false,
        "name": "1hprr3TI",
        "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABjV8GvwpSs.....",
        "scope": "user",
        "type": "ssh"
      }
    }
  ],
  "page_info": {
    "current_count": 49,
    "next_marker": "KeyPair-dxxx",
    "previous_marker": "KeyPair-xxxx"
  }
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
