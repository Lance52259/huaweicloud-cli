# DownloadData

文件下载

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/data/download`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --range_end
    optional    integer    body    指定下载对象的结束位置
  --range_start
    optional    integer    body    指定下载对象的开始位置
  --type
    optional    string    body    -
  --url
    optional    string    body    资源地址(支持https、obs地址)
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth DownloadData/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth DownloadData/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "range_end": 0,
    "range_start": 0,
    "type": "PRIVATE",
    "url": "https://eihealth-6a713322-72ad-4080-bdcb-acf571576015.obs.cn-north-4.myhuaweicloud.com/test.txt"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth DownloadData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
