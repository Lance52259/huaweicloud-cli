# RegisterImei

支持固定机卡重绑(需要上传IMEI，将SIM卡绑定到指定IMEI的设备)和普通机卡重绑(会清除之前绑定的设备,将SIM卡绑定到正在使用的设备)，接口仅支持中国电信卡，中国移动卡调用。中国电信卡单卡每月只允许重绑2次，中国移动卡仅支持普通机卡重绑。注：由于运营商侧业务限制，建议您同一张SIM卡不要同时执行多种不同业务的操作。

- 云服务：GSL（GSL）
- 接口版本：v3
- 请求方式：`POST /v1/sim-cards/{{sim_card_id}}/bind-device`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --sim_card_id
    required    integer    path    SIM卡标识，如果SIM卡标识传0则表示需要根据iccid处理。可通过[查询SIM卡列表接口](https://support.huaweicloud.com/api-ocgsl/gsl_07_0008.html)获取
  --bind_type
    required    integer    body    绑定类型(1:普通机卡重绑，2：固定机卡重绑)
  --iccid
    optional    string    body    iccid，传入的sim_card_id为0,则根据iccid进行处理
  --imei
    optional    string    body    设备IMEI,84584xxxxxx
```

## 请求示例

1. 执行 `hcloud GSL RegisterImei --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GSL RegisterImei --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bind_type": 1,
    "iccid": "value",
    "imei": "value"
  },
  "path": {
    "sim_card_id": 1
  }
}
```

```bash
hcloud GSL RegisterImei --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  work_order_id
    integer    业务受理单号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "work_order_id": 1000001
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "GSL.00010004",
  "error_msg": "参数异常"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "GSL.00010003",
  "error_msg": "系统繁忙，请稍后重试。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
