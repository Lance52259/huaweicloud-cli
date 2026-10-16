# ListConfigTemplates

查询租户的参数模板列表，支持按照条件查询

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/config-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    模板类型
  --cache_mode
    optional    string    query    缓存实例类型。取值范围如下：
    - single：表示单机实例
    - ha：表示主备实例
    - cluster：表示cluster集群实例
    - proxy：表示Proxy集群实例
    [- ha_rw_split：表示读写分离实例](tag:hws)
  --description
    optional    string    query    模板的描述信息
  --engine
    optional    string    query    缓存引擎：Redis[和Memcached](tag:hws,hws_hk,ocb,sbc,tm,ctc,cmcc)。
  --engine_version
    optional    string    query    缓存版本。
    
    当缓存引擎为Redis时，取值为[3.0/4.0/5.0](tag:ctc,cmc)[3.0/4.0/5.0/6.0](tag:ocb,otc,sbc,g42,tm)[4.0/5.0/6.0](tag:hws,hws_hk)。
    
    [当缓存引擎为Memcached时，该字段为可选，取值为空。](tag:hws,hws_hk,ocb,sbc,tm,ctc,cmcc)
  --limit
    optional    integer    query    每页显示条数，最小值为1，最大值为1000，若不设置该参数，则为10。
  --name
    optional    string    query    参数模板名称，支持模糊查找
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --template_id
    optional    string    query    模板ID
```

## 请求示例

1. 执行 `hcloud DCS ListConfigTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS ListConfigTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cache_mode": "value",
    "description": "value",
    "engine": "value",
    "engine_version": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "template_id": "value",
    "type": "value"
  }
}
```

```bash
hcloud DCS ListConfigTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_num
    integer    模板个数。
  templates.[N].template_id
    string    模板ID
  templates.[N].cache_mode
    string    缓存实例类型。取值范围如下：
    - single：表示单机实例
    - ha：表示主备实例
    - cluster：表示cluster集群实例
    - proxy：表示Proxy集群实例
    [- ha_rw_split： 表示读写分离实例](tag:hws)
  templates.[N].description
    string    模板的描述信息
  templates.[N].engine
    string    缓存引擎：Redis[和Memcached](tag:hws,hws_hk,ocb,sbc,tm,ctc,cmcc)。
  templates.[N].engine_version
    string    缓存版本。
    
    当缓存引擎为Redis时，取值为4.0或5.0。
    
    [当缓存引擎为Memcached时，该字段为可选，取值为空。](tag:hws,hws_hk,ocb,sbc,tm,ctc,cmcc)
  templates.[N].name
    string    模板名称
  templates.[N].product_type
    string    产品类型。
    取值范围如下：
    - generic：普通版
    - enterprise：企业版
  templates.[N].storage_type
    string    存储类型。
    取值范围如下：
    - DRAM
    - SSD
  templates.[N].type
    string    模板类型
  templates.[N].created_at
    string    模板创建时间，仅在自定义参数模板中有意义，格式例如：2023-05-10T11:09:35.802Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template_num": 1,
  "templates": [
    {
      "cache_mode": "single",
      "description": null,
      "engine": "Redis",
      "engine_version": "4.0",
      "name": "Default-Redis-4.0-single-generic-DRAM",
      "product_type": "generic",
      "storage_type": "DRAM",
      "template_id": "6",
      "type": "sys"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "111400063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
