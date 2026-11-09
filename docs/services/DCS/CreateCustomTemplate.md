# CreateCustomTemplate

创建自定义模板

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/config-templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DCS CreateCustomTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateCustomTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cache_mode": "ha",
    "description": "Test",
    "engine": "Redis",
    "engine_version": "4.0",
    "name": "Default-Redis-4.0-ha-generic-DRAM-zhucaijiang",
    "params": {
      "{*}": "value"
    },
    "template_id": "9",
    "type": "user"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS CreateCustomTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
