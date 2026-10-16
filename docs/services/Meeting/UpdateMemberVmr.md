# UpdateMemberVmr

企业用户登录后可以修改分配给用户的云会议室及个人会议ID。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/dcs/member/vmr/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Meeting UpdateMemberVmr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdateMemberVmr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "allowGustFirst": true,
    "chairPwd": "value",
    "gustFirstNotice": true,
    "gustPwd": "value",
    "vmrName": "value"
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud Meeting UpdateMemberVmr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
