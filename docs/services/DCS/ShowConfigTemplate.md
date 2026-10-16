# ShowConfigTemplate

查询参数模板详情

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/config-templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    模板ID
  --type
    required    string    query    模板类型
```

## 请求示例

```bash
hcloud DCS ShowConfigTemplate --cli-profile=profileName --project_id=value --template_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_id
    string    模板ID
  cache_mode
    string    缓存实例类型。取值范围如下：
    - single：表示单机实例
    - ha：表示主备实例
    - cluster：表示cluster集群实例
    - proxy：表示Proxy集群实例
    [- ha_rw_split： 表示读写分离实例](tag:hws)
  description
    string    模板的描述信息
  engine
    string    缓存引擎：Redis[和Memcached](tag:hws,hws_hk,ocb,sbc,tm,ctc,cmcc)。
  engine_version
    string    缓存版本。
    
    当缓存引擎为Redis时，取值为4.0或5.0。
    
    [当缓存引擎为Memcached时，该字段为可选，取值为空。](tag:hws,hws_hk,ocb,sbc,tm,ctc,cmcc)
  name
    string    模板名称
  product_type
    string    产品类型。
    取值范围如下：
    - generic：普通版
    - enterprise：企业版
  storage_type
    string    存储类型。
    取值范围如下：
    - DRAM
    - SSD
  type
    string    模板类型
  created_at
    string    模板创建时间，仅在自定义参数模板中有意义，格式例如：2023-05-10T11:09:35.802Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cache_mode": "ha_rw_split",
  "created_at": "2023-05-10T11:46:21.290Z",
  "description": null,
  "engine": "Redis",
  "engine_version": "4.0",
  "name": "test",
  "product_type": "generic",
  "storage_type": "DRAM",
  "template_id": "bfa904a1-27a4-4387-9f0e-44a524c8a244",
  "type": "user"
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
