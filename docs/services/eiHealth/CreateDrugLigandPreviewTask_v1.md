# CreateDrugLigandPreviewTask

创建配体文件预览任务，支持SMI、SDF、PDB、MOL2

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/ligand/preview`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --ligand_file.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --count_limit
    optional    integer    body    计数上限，若分子数量大于计数上限，则终止计数并在结果中标明计数不完整（has_more=true），计数数量应不小于preview_count
  --generate_3d
    optional    boolean    body    是否生成3D构象，默认为true
  --ligand_file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --ligand_file.format
    optional    string    body    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  --ligand_file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --preview_count
    optional    integer    body    预览数量，若分子数量大于预览数量，则超出预览数量部分只做计数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth CreateDrugLigandPreviewTask/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDrugLigandPreviewTask/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "count_limit": 0,
    "generate_3d": true,
    "ligand_file": {
      "data": "raw_data",
      "format": "PDB",
      "source": "EXTRANET",
      "url": "https://files.rcsb.org/download/1TQN.pdb"
    },
    "preview_count": 0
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
hcloud eiHealth CreateDrugLigandPreviewTask/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "c05ebc2029c24699af2354f67391604c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
