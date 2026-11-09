# ChangeServerOsWithCloudInit

切换弹性云服务器操作系统。支持弹性云服务器数据盘不变的情况下，使用新镜像重装系统盘。

调用该接口后，系统将卸载系统盘，然后使用新镜像重新创建系统盘，并挂载至弹性云服务器，实现切换操作系统功能。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudservers/{{server_id}}/changeos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --os-change.imageid
    required    string    body    切换系统所使用的新镜像的ID，格式为UUID。
    
    镜像的ID可以从控制台或者参考[《镜像服务API参考》](https://support.huaweicloud.com/api-ims/ims_03_0702.html)的“查询镜像列表”的章节获取。
  --os-change.adminpass
    optional    string    body    云服务器管理员帐户的初始登录密码。
    
    其中，Windows管理员帐户的用户名为Administrator。
    
    建议密码复杂度如下：
    
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。
    
    > 说明：
    > 
    - Windows云服务器的密码，不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
    - 对于Linux弹性云服务器也可使用user_data字段实现密码注入，此时adminpass字段无效。
    - adminpass和keyname不能同时有值。
    - adminpass和keyname如果同时为空，此时，metadata中的user_data属性必须有值。
    - 对于已安装Cloud-init的云服务器，使用adminpass字段切换操作系统时，系统如果提示您使用keypair方式切换操作系统，表示当前区域暂不支持使用密码方式。
  --os-change.isAutoPay
    optional    string    body    下单订购后，是否自动从客户的账户中支付，而不需要客户手动去进行支付。
  --os-change.keyname
    optional    string    body    密钥名称。
    
    密钥可以通过密钥创建接口进行创建（请参见[创建和导入SSH密钥](https://support.huaweicloud.com/api-dew/CreateKeypair.html)），或使用SSH密钥查询接口查询已有的密钥（请参见[查询SSH密钥列表](https://support.huaweicloud.com/api-dew/ListKeypairs.html) ）。
  --os-change.metadata.BYOL
    optional    string    body    如果您已拥有操作系统或软件的许可证（一般是指按物理插槽数、物理内核数等进行认证的许可证），您可以通过自带许可（BYOL）的方式将业务完整迁移到云平台，继续使用您的许可证。
    - true： 使用自有license
    - 其他值： 视为非法参数，接口报错
  --os-change.metadata.__system__cmkid
    optional    string    body    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    
    > 说明：
    
    - 请参考[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)，通过HTTPS请求获取密钥ID。
  --os-change.metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  --os-change.metadata.user_data
    optional    string    body    重装云服务器过程中注入用户数据。
    
    支持注入文本、文本文件或gzip文件。注入内容最大长度32KB。注入内容，需要进行base64格式编码。
    
    了解更多用户数据注入请参考[用户数据注入](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)。
  --os-change.mode
    optional    string    body    取值为withStopServer ，支持开机状态下切换弹性云服务器操作系统。
    mode取值为withStopServer时，对开机状态的弹性云服务器执行切换操作系统操作，系统自动对云服务器先执行关机，再切换操作系统。
  --os-change.userid
    optional    string    body    用户ID。 说明 如果使用秘钥方式切换操作系统，则该字段为必选字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS ChangeServerOsWithCloudInit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ChangeServerOsWithCloudInit --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "os-change": {
      "adminpass": "1qazXSW@",
      "imageid": "e215580f-73ad-429d-b6f2-543394746666",
      "isAutoPay": "string",
      "keyname": "KeyPair-6666",
      "metadata": {
        "BYOL": "",
        "__system__cmkid": "1189efbf-d48b-46ad-a823-94b942e2a000",
        "__system__encrypted": "0",
        "user_data": "string"
      },
      "mode": "withStopServer",
      "userid": "7e25b1da389f4697a79df3a0e5bd6666"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS ChangeServerOsWithCloudInit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
