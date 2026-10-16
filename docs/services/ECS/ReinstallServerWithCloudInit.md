# ReinstallServerWithCloudInit

重装弹性云服务器的操作系统。支持弹性云服务器数据盘不变的情况下，使用原镜像重装系统盘。

调用该接口后，系统将卸载系统盘，然后使用原镜像重新创建系统盘，并挂载至弹性云服务器，实现重装操作系统功能。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudservers/{{server_id}}/reinstallos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --os-reinstall.adminpass
    optional    string    body    云服务器管理员帐户的初始登录密码。
    其中，Windows管理员帐户的用户名为Administrator。
    建议密码复杂度如下：
    
    - 长度为8-26位。
    - 密码至少必须包含大写字母、小写字母、数字和特殊字符（!@$%^-_=+[{}]:,./?）中的三种。 
    
    > 说明：
    
    - 对于Windows弹性云服务器，密码不能包含用户名或用户名的逆序，不能包含用户名中超过两个连续字符的部分。
    - 对于Linux弹性云服务器也可使用user_data字段实现密码注入，此时adminpass字段无效。
    - adminpass和keyname不能同时有值。
    - adminpass和keyname如果同时为空，此时，metadata中的user_data属性必须有值。
  --os-reinstall.keyname
    optional    string    body    密钥名称。
    
    密钥可以通过密钥创建接口进行创建（请参见[创建和导入SSH密钥](https://support.huaweicloud.com/api-dew/CreateKeypair.html)），或使用SSH密钥查询接口查询已有的密钥（请参见[查询SSH密钥列表](https://support.huaweicloud.com/api-dew/ListKeypairs.html) ）。
  --os-reinstall.metadata.BYOL
    optional    string    body    如果您已拥有操作系统或软件的许可证（一般是指按物理插槽数、物理内核数等进行认证的许可证），您可以通过自带许可（BYOL）的方式将业务完整迁移到云平台，继续使用您的许可证。
    - true： 使用自有license
    - 其他值： 视为非法参数，接口报错
  --os-reinstall.metadata.__system__cmkid
    optional    string    body    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    
    > 说明：
    
    - 请参考[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)，通过HTTPS请求获取密钥ID。
  --os-reinstall.metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    
    该字段不存在时，云硬盘默认为不加密。
  --os-reinstall.metadata.user_data
    optional    string    body    重装云服务器过程中注入用户数据。
    
    支持注入文本、文本文件或gzip文件。注入内容最大长度32KB。注入内容，需要进行base64格式编码。
    
    了解更多用户数据注入请参考[用户数据注入](https://support.huaweicloud.com/usermanual-ecs/zh-cn_topic_0032380449.html)。
  --os-reinstall.mode
    optional    string    body    取值为withStopServer ，支持开机状态下重装弹性云服务器。
    mode取值为withStopServer时，对开机状态的弹性云服务器执行重装操作，系统自动对云服务器先执行关机，再重装操作系统。
  --os-reinstall.userid
    optional    string    body    用户ID。当传入keyname参数时，此参数为必选。
```

## 请求示例

1. 执行 `hcloud ECS ReinstallServerWithCloudInit --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ReinstallServerWithCloudInit --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "os-reinstall": {
      "adminpass": "value",
      "keyname": "value",
      "metadata": {
        "BYOL": "value",
        "__system__cmkid": "value",
        "__system__encrypted": "value",
        "user_data": "value"
      },
      "mode": "value",
      "userid": "value"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS ReinstallServerWithCloudInit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
