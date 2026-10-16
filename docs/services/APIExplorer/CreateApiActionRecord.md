# CreateApiActionRecord

将用户调用接口信息上报到API Explorer

- 云服务：APIExplorer（APIExplorer）
- 接口版本：v1
- 请求方式：`POST /v1/apis/actions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --action_type
    required    string    body    调用接口类型
  --api_name
    optional    string    body    api名称
  --domain_id
    optional    string    body    租户id
  --info_version
    optional    string    body    版本号
  --product_short
    optional    string    body    产品短名
  --region_id
    optional    string    body    区域id
  --user_id
    optional    string    body    用户id
```

## 请求示例

1. 执行 `hcloud APIExplorer CreateApiActionRecord --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIExplorer CreateApiActionRecord --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action_type": "value",
    "api_name": "value",
    "domain_id": "value",
    "info_version": "value",
    "product_short": "value",
    "region_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud APIExplorer CreateApiActionRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIEXPLORER.1000",
  "error_msg": "The system is busy. Please try again later"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
