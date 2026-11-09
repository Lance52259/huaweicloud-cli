# CreateDiagnosisTask

诊断指定的缓存实例。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/diagnosis`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --begin_time
    required    string    body    诊断开始时间。UNIX时间戳，单位毫秒。
  --end_time
    required    string    body    诊断结束时间。UNIX时间戳，单位毫秒。
  --node_ip_list.[N]
    optional    array<string>    body    诊断节点IP列表。默认诊断所有节点。
    非读写分离实例查询方法如下：
      - 方法一：参考[查看实例信息](https://support.huaweicloud.com/usermanual-dcs/dcs-ug-0312016.html)。
      - 方法二：调用[查询指定实例](https://support.huaweicloud.com/api-dcs/ShowInstance.html)查询。
    
    读写分离实例查询方法：调用[查询分片信息](https://support.huaweicloud.com/api-dcs/ListGroupReplicationInfo.html#ListGroupReplicationInfo__response_InstanceReplicationListInfo)。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS CreateDiagnosisTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateDiagnosisTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "begin_time": 1618922659000,
    "end_time": 1618922679000,
    "node_ip_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS CreateDiagnosisTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  report_id
    string    报告ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "report_id": "716c9cca-8ce2-4a89-b3db-7cee209d6379"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
