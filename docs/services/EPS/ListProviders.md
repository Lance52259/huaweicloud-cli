# ListProviders

查询企业项目支持的服务

- 云服务：EPS（EPS）
- 接口版本：v1
- 请求方式：`GET /v1.0/enterprise-projects/providers`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    查询记录数默认为200，limit最多为200, 最小值为1
  --locale
    optional    string    query    指定显示语言
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询，必须为数字，不能为负数，默认为0
  --provider
    optional    string    query    云服务名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud EPS ListProviders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EPS ListProviders --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "locale": "value",
    "offset": 1,
    "provider": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud EPS ListProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  providers.[N].provider
    string    云服务名称
  providers.[N].provider_i18n_display_name
    string    云服务显示名称，可以通过参数中的'locale'设置语言
  providers.[N].resource_types.[N].resource_type
    string    资源类型名称
  providers.[N].resource_types.[N].resource_type_i18n_display_name
    string    资源类型显示名称，可以通过参数中'locale'设置语言
  providers.[N].resource_types.[N].regions.[N]
    array<string>    支持的region列表
  providers.[N].resource_types.[N].global
    boolean    是否是全局类型的资源
  total_count
    integer    当前支持的云服务总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "providers": [
    {
      "provider": "evs",
      "provider_i18n_display_name": "Elastic Volume Service",
      "resource_types": {
        "global": false,
        "regions": [
          "cn-north-1"
        ],
        "resource_type": "disk",
        "resource_type_i18n_display_name": "volume"
      }
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
