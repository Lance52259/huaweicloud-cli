# CountInternetBandwidth

查询全域公网带宽个数

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/geip/internet-bandwidths/count`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    租户账号ID，获取租户账号ID请参见[租户账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)
  --access_site
    optional    array    query    根据接入点过滤
  --enterprise_project_id
    optional    array    query    根据企业项目ID过滤
  --id
    optional    array    query    根据资源ID过滤
  --name
    optional    array    query    根据名称过滤
  --name_like
    optional    string    query    根据名称模糊匹配
  --size
    optional    array    query    根据全域公网带宽大小过滤
  --status
    optional    array    query    根据资源状态过滤
  --tags
    optional    array    query    根据标签过滤
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GEIP CountInternetBandwidth --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP CountInternetBandwidth --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "access_site": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "name_like": "value",
    "size": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "tags": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GEIP CountInternetBandwidth --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    本次请求的编号
  internet_bandwidths
    object    池子列表
  internet_bandwidths.count
    integer    全域公网带宽的数目
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internet_bandwidth": {
    "count": 7
  },
  "request_id": "597f62880e9ae47dc296adba3378a1f2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
