# ModifyEndpoint

'根据endpoint seq_id修改endpoint'

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" 
-d "{'active':true,'catalogId':0,'defaultOpen':false,'domainType':'vmall',
'endpoint':'https://127.0.0.1:31943/motenantconsolehomewebsite/#/home','endpointScope':'region','id':'home',
'name':'控制台首页','serviceOrder':0,'shortName':'控制台首页','version':'v1.0',"visible": true}"
-X PUT "https://{endpoint}/silvan/rest/v1.0/endpoints/{seq_id}"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /silvan/rest/v1.0/endpoints/{{seq_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --seq_id
    required    integer    path    endpoint在数据表中生成的资源ID
  --catalogId
    required    integer    body    服务所属大类ID
  --endpoint
    required    string    body    服务的入口地址，即在页面上点击服务endpoint时跳转的地址，需为合法的URL
  --id
    required    string    body    endpoint id, id不能修改
  --name
    required    string    body    endpoint名称，由不带<、>的字符组成，长度范围1~100
  --shortName
    required    string    body    服务名缩写，收藏显示的name，由不带<、>的字符组成，长度范围1~100
  --version
    required    string    body    api版本，暂时没用到，按常规取"1.0"即可，由不带<、>的字符组成，长度范围1~10
  --visible
    required    boolean    body    endpoint对应的visible信息
  --customCatalogId
    optional    string    body    所属自定义服务目录ID，由不包含“<”、“>”的字符组成，长度范围0~36
  --defaultOpen
    optional    boolean    body    服务是否默认开放
  --deployMode
    optional    string    body    部署模式，默认为空，全局endpoint为"global"
  --description
    optional    string    body    服务的描述，由不包含“<”、“>”的字符组成，长度范围0~1024
  --domainType
    optional    string    body    分销商类型，由不包含“<”、“>”的字符组成，长度范围0~100
  --endpointScope
    optional    string    body    默认为region global 级别的服务注册为“global”
  --nonsupportRegions
    optional    string    body    服务不上线的region，由不包含“<”、“>”的字符组成，长度范围0~255
  --regionId
    optional    string    body    当前endpoint所在的region值，由不包含“<”、“>”的字符组成，长度范围0~50
  --serviceCss
    optional    string    body    endpoint在页面上的服务样式，由不包含“<”、“>”的字符组成，长度范围0~100
  --serviceOrder
    optional    integer    body    服务在其目录中的排序
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ModifyEndpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ModifyEndpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "catalogId": 1,
    "customCatalogId": "value",
    "defaultOpen": true,
    "deployMode": "value",
    "description": "value",
    "domainType": "value",
    "endpoint": "value",
    "endpointScope": "value",
    "id": "value",
    "name": "value",
    "nonsupportRegions": "value",
    "regionId": "value",
    "serviceCss": "value",
    "serviceOrder": 1,
    "shortName": "value",
    "version": "value",
    "visible": true
  },
  "path": {
    "seq_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ModifyEndpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operate": "success"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
