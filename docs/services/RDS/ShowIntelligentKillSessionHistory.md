# ShowIntelligentKillSessionHistory

查询一键kill会话历史

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/ops/intelligent-kill-session/history`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id
  --end_time
    optional    integer    query    查询结束时间
  --page_num
    optional    integer    query    查询页编号
  --page_size
    optional    integer    query    查询分页大小
  --start_time
    optional    integer    query    查询开始时间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ShowIntelligentKillSessionHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ShowIntelligentKillSessionHistory --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "page_num": 1,
    "page_size": 1,
    "start_time": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ShowIntelligentKillSessionHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "history": [
    {
      "download_link": "https://dbsbucket-0-cn-southwest-244-f36a91159fbd44d8927e100fa8695ee5.obs.cn-southwest-244.ulanqab.huawei.com:443/0cf6f193231e41feac6deabbf6620274_instanceId_aa650a108f034e83b24486fd1ff7be2fin01_OneClickKillSession/1753061903381_1753061905_1753061905.tar.gz?AWSAccessKeyId=A73CYSZNIARONC64E7ZR\u0026Expires=1753106674\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=e7R4UJyS6nvFqm%2FY8ygEBDRwEcw%3D",
      "end_time": 1753061905,
      "start_time": 1753061905,
      "task_id": "1753061903381"
    },
    {
      "download_link": "https://dbsbucket-0-cn-southwest-244-f36a91159fbd44d8927e100fa8695ee5.obs.cn-southwest-244.ulanqab.huawei.com:443/0cf6f193231e41feac6deabbf6620274_instanceId_aa650a108f034e83b24486fd1ff7be2fin01_OneClickKillSession/1753104595497_1753104597_1753104597.tar.gz?AWSAccessKeyId=A73CYSZNIARONC64E7ZR\u0026Expires=1753106674\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=1Di7%2F%2FzBDDuTeL%2BZ9pJ4Beajkts%3D",
      "end_time": 1753104597,
      "start_time": 1753104597,
      "task_id": "1753104595497"
    }
  ],
  "total_count": 2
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
