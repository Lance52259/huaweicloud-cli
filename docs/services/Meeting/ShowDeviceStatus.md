# ShowDeviceStatus

调用本接口可以查询硬终端的状态。
硬终端与发起查询请求的帐号需在同一企业下，否则会鉴权失败。


- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/acs/ap/userstatus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    token鉴权
  --[N]
    optional    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud Meeting ShowDeviceStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting ShowDeviceStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json

```

```bash
hcloud Meeting ShowDeviceStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].Number
    string    终端号码
  [N].RegStatus
    string    注册状态。
    * 1：是未注册上
    * 0：是已注册
  [N].CallStatus
    string    呼叫状态。
    * 0：未上线
    * 1：空闲中
    * 2：使用中
    * 3：非会议硬终端统一的无效值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "CallStatus": "1",
    "Number": "80001236",
    "RegStatus": "0"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
