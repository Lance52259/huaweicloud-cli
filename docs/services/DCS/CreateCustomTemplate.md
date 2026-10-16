# CreateCustomTemplate

创建自定义模板

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/config-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    模板名称
  --params.{*}
    required    string    body    参数配置信息
  --template_id
    required    string    body    来源系统模板ID
  --type
    required    string    body    模板类型
  --cache_mode
    optional    string    body    缓存实例类型。取值范围如下：
    - single：表示单机实例
    - ha：表示主备实例
    - cluster：表示cluster集群实例
    - proxy：表示Proxy集群实例
    [- ha_rw_split： 表示读写分离实例](tag:hws)
  --description
    optional    string    body    模板的描述信息
  --engine
    optional    string    body    缓存引擎：Redis[和Memcached](tag:hws,hws_hk,ocb,sbc,tm,ctc,cmcc)。
  --engine_version
    optional    string    body    缓存版本。
    
    当缓存引擎为Redis时，取值为4.0或5.0。
    
    [当缓存引擎为Memcached时，该字段为可选，取值为空。](tag:hws,hws_hk,ocb,sbc,tm,ctc,cmcc)
```

## 请求示例

1. 执行 `hcloud DCS CreateCustomTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateCustomTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cache_mode": "value",
    "description": "value",
    "engine": "value",
    "engine_version": "value",
    "name": "value",
    "params": {
      "{*}": "value"
    },
    "template_id": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DCS CreateCustomTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    模板ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "efb1ba06-d3cd-4a77-9173-16f70f2d1343"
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
