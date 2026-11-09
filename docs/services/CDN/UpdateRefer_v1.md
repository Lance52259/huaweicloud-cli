# UpdateRefer

设置Referer过滤规则。通过设置过滤策略，对访问者身份进行识别和过滤，实现限制访问来源的目的。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`PUT /v1.0/cdn/domains/{{domain_id}}/referer`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    加速域名ID。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示修改当前企业项目下加速域名的配置，"all"代表所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --referer.referer_type
    required    integer    body    Referer类型。取值：0代表不设置Referer过滤；1代表黑名单；2代表白名单。默认取值为0。
  --referer.include_empty
    optional    boolean    body    是否包含空Referer。如果是黑名单并开启该选项，则表示无referer不允许访问。如果是白名单并开启该选项，则表示无referer允许访问。ttrue:包含，false：不包含，默认值false。
  --referer.referer_list
    optional    string    body    请输入域名或IP地址，以“;”进行分割，域名、IP地址可以混合输入，支持泛域名添加。输入的域名、IP地址总数不超过400个。当设置防盗链时，此项必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN UpdateRefer/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateRefer/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "referer": {
      "include_empty": true,
      "referer_list": "string",
      "referer_type": 0
    }
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN UpdateRefer/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  referer.referer_type
    integer    Referer类型。取值：0代表不设置Referer过滤；1代表黑名单；2代表白名单。默认取值为0。
  referer.referer_list
    string    ：配置的referer地址。
  referer.include_empty
    boolean    是否包含空Referer。如果是黑名单并开启该选项，则表示无referer不允许访问。如果是白名单并开启该选项，则表示无referer允许访问。默认不包含,true：包含，false：不包含。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "referer": {
    "include_empty": false,
    "referer_list": "www.example1.com;www.example2.com",
    "referer_type": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
