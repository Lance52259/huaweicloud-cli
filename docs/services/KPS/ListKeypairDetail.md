# ListKeypairDetail

查询SSH密钥对详细信息

- 云服务：KPS（KPS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/keypairs/{{keypair_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --keypair_name
    required    string    path    密钥对名称
```

## 请求示例

```bash
hcloud KPS ListKeypairDetail --cli-profile=profileName --project_id=value --keypair_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keypair.name
    string    SSH密钥对的名称
  keypair.id
    integer    SSH密钥对的ID
  keypair.type
    string    SSH密钥对的类型。ssh或x509。
  keypair.scope
    string    租户级或者用户级。domain或user。
  keypair.public_key
    string    SSH密钥对对应的publicKey信息
  keypair.fingerprint
    string    SSH密钥对应指纹信息
  keypair.is_key_protection
    boolean    是否托管密钥
  keypair.deleted
    boolean    SSH密钥对删除的标记
  keypair.description
    string    SSH密钥对的描述信息
  keypair.user_id
    string    SSH密钥对所属的用户信息
  keypair.create_time
    integer    SSH密钥对创建的时间，时间戳，即从1970年1月1日至该时间的总秒数
  keypair.delete_time
    integer    SSH密钥对删除的时间，时间戳，即从1970年1月1日至该时间的总秒数
  keypair.update_time
    integer    SSH密钥对的更新时间，时间戳，即从1970年1月1日至该时间的总秒数
  keypair.frozen_state
    integer    冻结状态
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
  keypair.key_id
    string    密钥ID。
  keypair.algorithm
    string    生成算法。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keypair": {
    "create_time": 1581507580000,
    "delete_time": null,
    "deleted": false,
    "description": "12345",
    "fingerprint": "65:ca:87:0a:16:86:59:ea:57:ea:18:37:58:e2:04:b0",
    "frozen_state": 0,
    "id": 116248,
    "is_key_protection": false,
    "name": "1hprr3TI",
    "public_key": "ssh-rsa AAAGenerated-by-Nova\n",
    "scope": "user",
    "type": "ssh",
    "update_time": null,
    "user_id": "6c2a33b1b8474d0dbac0a24297127525"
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
