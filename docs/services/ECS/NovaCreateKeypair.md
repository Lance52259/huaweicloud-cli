# NovaCreateKeypair

创建SSH密钥，或把公钥导入系统，生成密钥对。

创建SSH密钥成功后，请把响应数据中的私钥内容保存到本地文件，用户使用该私钥登录云服务器云主机。为保证云服务器云主机器安全，私钥数据只能读取一次，请妥善保管。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/os-keypairs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --keypair.name
    required    string    body    密钥名称。
    
    新创建的密钥名称不能和已有密钥名称相同。
  --keypair.public_key
    optional    string    body    导入的公钥信息。
    
    建议导入的公钥长度不大于1024字节。
    
    说明：
    
    - 长度超过1024字节会导致云服务器注入该密钥失败。
  --keypair.type
    optional    string    body    密钥类型，值为“ssh”或“x509”。
    
    说明：
    
    - 微版本2.2支持。
  --keypair.user_id
    optional    string    body    密钥的用户ID。
    
    说明：
    
    - 微版本2.10支持。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS NovaCreateKeypair --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateKeypair --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "keypair": {
      "name": "test",
      "public_key": "ssh-rsaAAAAB3NzaC1yc2EAAAADAQABAAABAQDWNgTxQYeBzK9LYy4IakX7IsIl5j5zqR6BU2GJaEg3",
      "type": "ssh",
      "user_id": "62e37fbbbd6242739996b0792df66666"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS NovaCreateKeypair --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  keypair.fingerprint
    string    密钥对应指纹信息。
  keypair.name
    string    密钥名称。
  keypair.public_key
    string    密钥对应publicKey信息。
  keypair.private_key
    string    密钥对应privateKey信息。
    
    - 创建SSH密钥时，响应中包括private_key的信息。
    - 导入SSH密钥时，响应中不包括private_key的信息。
  keypair.user_id
    string    密钥所属用户ID。
  keypair.type
    string    密钥类型，默认“ssh”
    
    微版本2.2以上支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "keypair": {
    "fingerprint": "fc:47:b5:c3:7d:25:32:d5:d2:0c:19:f9:62:ac:8c:5a",
    "name": "demo",
    "private_key": "-----BEGIN RSA PRIVATE KEY-----\n******\n-----END RSA PRIVATE KEY-----\n",
    "public_key": "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQDWNgTxQYeBzK9LYy4IakX7IsIl5j5zqR6BU2GJaEg3RK6dlS7rKFQhvy/V/1emK+GT/7P8up9VsMZ9Dx6PBOLow5p+2/wGsMlwDJpWiQ8zNnEMg+u/Ar/ZhYHAMyKEAOOJxIcnPoUgxfNdj/eiXV98AabsBdUA7QD30Og8F4Bmn2lii/WD9KbQQVjb7kbB3gNIJpGTUcoX73arorqkq/ppaLRmmwMJ7bTIGl8/0MWU2Dy+eTByOaDMb2htbB+j8ZXyEu7Oooy0NaSd+PNHv3PZ9OIVO7gd1lyoTRvCMK/F346+zmZtk5EASSOx5RifnSwk3NtugVjXs9GMJfFLBRib Generated-by-Nova\n",
    "type": "ssh",
    "user_id": "6fc0d2cbbfab40b199874b97097e913d"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
