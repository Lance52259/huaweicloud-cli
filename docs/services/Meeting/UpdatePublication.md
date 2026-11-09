# UpdatePublication

修改信息窗发布。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v1/usg/sss/publications/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --id
    required    string    path    发布ID。
  --deptList.[N]
    required    array<string>    body    发布到部门编码列表。
  --deviceList.[N]
    required    array<string>    body    发布到设备用户ID列表。
  --endTime
    required    integer    body    结束时间。
  --publishName
    required    string    body    发布名称。
  --startTime
    required    integer    body    开始时间。
  --programList.[N]
    optional    array<string>    body    发布节目ID列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Meeting UpdatePublication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting UpdatePublication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "deptList": [
      {}
    ],
    "deviceList": [
      {}
    ],
    "endTime": 253402271999000,
    "programList": [
      {}
    ],
    "publishName": "u0XXszQ9MV",
    "startTime": 0
  },
  "path": {
    "id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Meeting UpdatePublication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
