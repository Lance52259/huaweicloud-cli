# ListInstanceApp

实例安装应用列表查询。
调用此api的前提条件是租户需要先购买实例。
接口返回租户实例中安装的应用列表信息。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/app-list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例id
  --page_no
    required    integer    query    分页页码
  --page_size
    required    integer    query    分页大小
  --app_type
    optional    integer    query    应用类型。1: 系统应用, 2: 三方应用, 为空默认查询全部应用
```

## 请求示例

1. 执行 `hcloud KooPhone ListInstanceApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooPhone ListInstanceApp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "app_type": 1,
    "page_no": 1,
    "page_size": 1
  }
}
```

```bash
hcloud KooPhone ListInstanceApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.result.[N].app_name
    string    应用名称
  data.result.[N].app_version
    string    应用版本
  data.result.[N].app_pkg
    string    应用包名
  data.result.[N].icon_url
    string    图标地址
  data.page_no
    integer    分页页码
  data.page_size
    integer    每页条数
  data.total_count
    integer    元素总数
  error_code
    string    错误码
  error_msg
    string    错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "page_no": 1,
    "page_size": 100,
    "result": [
      {
        "app_name": "主题壁纸",
        "app_pkg": "com.iotouch.change",
        "app_version": "1.10.2.25040312",
        "icon_url": "https://obs-koophone-sdv.obs.cn-north-7.ulanqab.huawei.com/chp_admin/sh/app/icon/1909570541652512769/2025-12/1764676716664_com.iotouch.change_Yj2naetX3lFVZQj7j6vsan8uGef-VV-7.png?AccessKeyId=IFFGNN1DLRSHQS32DNVS\u0026Expires=1768374048\u0026Signature=2E4k4p2OgGZxjkbqEes6VL1ZPD8%3D"
      },
      {
        "app_name": "华为应用市场",
        "app_pkg": "com.huawei.appmarket",
        "app_version": "14.1.1.300",
        "icon_url": "https://obs-koophone-sdv.obs.cn-north-7.ulanqab.huawei.com/chp_admin/sh/app/icon/1909570541652512769/2025-09/1757063185870_com.huawei.appmarket_4IcuxN0ME5w-l5k3Vl6jRu5Iw3sdzUYs.png?AccessKeyId=IFFGNN1DLRSHQS32DNVS\u0026Expires=1768374048\u0026Signature=yzaekoGMHSn8MPY242NHEgKNORU%3D"
      }
    ],
    "total_count": 72
  },
  "error_code": "0",
  "error_msg": "OK"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
