# ShowVodRetrieval

## 典型场景 ##
 用于查询点播低频和归档取回量统计数据。<br/>

## 接口功能 ##
 用于查询点播低频和归档取回量统计数据。<br/>


- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/asset/vod-retrieval`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    optional    string    query    结束时间
  --interval
    optional    integer    query    采样间隔，单位：秒，取值说明：
    时间跨度1天：1小时、4小时、8小时，分别对应3600秒、14400秒和28800秒。
    时间跨度2~7天：1小时、4小时、8小时、1天，分别对应3600秒、14400秒、28800秒和86400秒。
    时间跨度8~31天：4小时、8小时、1天，分别对应14400秒、28800秒和86400秒。
    如果不传，默认取对应时间跨度的最小间隔。
  --start_time
    optional    string    query    开始时间
```

## 请求示例

```bash
hcloud VOD ShowVodRetrieval --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  start_time
    string    统计起始时间
  interval
    integer    采样时间间隔
  sample_data.[N].retrieval_warm
    number    低频取回量
  sample_data.[N].retrieval_cold
    number    归档标准取回量
  sample_data.[N].retrieval_cold_speed
    number    归档快速取回量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "interval": 0,
  "sample_data": [
    {
      "retrieval_cold": 0,
      "retrieval_cold_speed": 0,
      "retrieval_warm": 0
    }
  ],
  "start_time": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
