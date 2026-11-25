# ListWebFrameworkHostInfo

查询指定Web框架的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/host/web-framework`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    required    string    query    **参数解释**:
    资产类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机资产
    - container：容器资产
    - serverless：Serverless安全场景
    
    **默认取值**:
    host
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --file_name
    optional    string    query    **参数解释**:
    文件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
    **默认取值**:
    不涉及
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --part_match
    optional    boolean    query    **参数解释**:
    是否模糊匹配，默认false表示精确匹配
    **约束限制**:
    不涉及
    **取值范围**:
    - true：模糊匹配
    - false：精确匹配
    
    **默认取值**:
    false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListWebFrameworkHostInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebFrameworkHostInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "file_name": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "part_match": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListWebFrameworkHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    总数
    **取值范围**
    最小值0，最大值10000
  data_list.[N].agent_id
    string    **参数解释**
    agent id
    **取值范围**
    字符长度1-64
  data_list.[N].host_id
    string    **参数解释**
    主机id
    **取值范围**
    字符长度1-64
  data_list.[N].host_name
    string    **参数解释**
    服务器名称
    **取值范围**
    字符长度1-64
  data_list.[N].host_ip
    string    **参数解释**
    服务器ip
    **取值范围**
    字符长度1-64
  data_list.[N].name
    string    **参数解释**:
    web框架名称
    **取值范围**:
    字符长度1-256
  data_list.[N].version
    string    **参数解释**:
    web框架版本
    **取值范围**:
    字符长度1-512
  data_list.[N].path
    string    **参数解释**:
    web框架文件路径
    **取值范围**:
    字符长度1-512
  data_list.[N].record_time
    integer    **参数解释**:
    web框架扫描时间
    **取值范围**:
    最小值0，最大值2^63-1
  data_list.[N].catalogue
    string    **参数解释**:
    软件的类型
    **取值范围**:
    字符长度1-32
  data_list.[N].file_name
    string    **参数解释**:
    web框架文件名称
    **取值范围**:
    字符长度1-256
  data_list.[N].file_type
    string    **参数解释**:
    web框架文件类型
    **取值范围**:
    字符长度1-32
  data_list.[N].gid
    integer    **参数解释**:
    web框架进程gid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].hash
    string    **参数解释**:
    web框架文件哈希
    **取值范围**:
    字符长度1-64
  data_list.[N].is_embedded
    integer    **参数解释**:
    是否是压缩的文件
    **取值范围**:
    - 0：不是压缩文件
    - 1：是压缩文件
  data_list.[N].mode
    string    **参数解释**:
    web框架文件权限
    **取值范围**:
    字符长度1-32
  data_list.[N].pid
    integer    **参数解释**:
    web框架进程pid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].proc_path
    string    **参数解释**:
    web框架进程路径
    **取值范围**:
    字符长度1-1024
  data_list.[N].uid
    integer    **参数解释**:
    web框架进程uid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].container_id
    string    **参数解释**:
    容器id
    **取值范围**:
    字符长度1-128
  data_list.[N].container_name
    string    **参数解释**:
    容器名称
    **取值范围**:
    字符长度1-256
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "9c2fbac4da71cd3398505bab80659db4ba1d203941d3da25cdfb3677376cd096",
      "catalogue": "web-framework",
      "container_id": "id",
      "container_name": "test",
      "file_name": "fastjson-1.2.83.jar",
      "file_type": "jar",
      "gid": 1,
      "hash": "641a4d65ab32fbfdccd9c718e3f83ebc4caabdb5e4fe5b3d51527c5fe692631d",
      "host_id": "c86852db-67e1-3684-89ce-e44da0de1398",
      "host_ip": "10.112.30.130",
      "host_name": "DESKTOP-IR68FI4",
      "is_embedded": 0,
      "mode": "-rw-r--r--",
      "name": "fastjson",
      "path": "C:\\Users\\w30074977\\AppData\\Roaming\\JetBrains\\IntelliJIdea2024.1\\plugins\\HWPluginStore\\lib\\fastjson-1.2.83.jar",
      "pid": 25320,
      "proc_path": "D:\\IntelliJ IDEA 2024.1.4\\bin\\idea64.exe",
      "record_time": 1743523314802,
      "uid": 1,
      "version": "1.2.83"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
