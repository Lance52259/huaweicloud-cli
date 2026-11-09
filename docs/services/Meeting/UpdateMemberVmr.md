# UpdateMemberVmr

企业用户登录后可以修改分配给用户的云会议室及个人会议ID。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/dcs/member/vmr/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --id
    required    string    path    云会议室ID。
  --allowGustFirst
    optional    boolean    body    是否允许来宾先入会。
  --chairPwd
    optional    string    body    主持人密码。4~16位的数字。
  --gustFirstNotice
    optional    boolean    body    云会议室被使用后是否通知会议室所有者。
  --gustPwd
    optional    string    body    来宾密码，设置为空字符串代表不设置来宾密码。
    4~16位的数字
  --vmrName
    optional    string    body    云会议室名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UpdateMemberVmr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateMemberVmr --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "allowGustFirst": true,
    "chairPwd": "666666",
    "gustFirstNotice": true,
    "gustPwd": "123456",
    "vmrName": "云会议室5104"
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UpdateMemberVmr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
