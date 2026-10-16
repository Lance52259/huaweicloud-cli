# CountMultiResources

查询用户各种资源总数。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/resources/multi-count`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --vendor
    required    string    query    厂商来源（默认RMS，可填RMS/ALI/AWS）
  --is_resource
    optional    boolean    query    是否为资源模块
  --region_id
    optional    string    query    区域 id
  --view_id
    optional    string    query    视图 id，视图模式下必填
```

## 请求示例

1. 执行 `hcloud COC CountMultiResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CountMultiResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "is_resource": true,
    "region_id": "value",
    "vendor": "value",
    "view_id": "value"
  }
}
```

```bash
hcloud COC CountMultiResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].resource_type
    string    资源类型
  data.[N].count
    integer    资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
