# RunDrugReceptorPreprocess

受体预处理，用于前端显示预处理后的受体

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/receptor/preprocess`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --file.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --add_hydrogen
    optional    boolean    body    增加氢原子
  --file.add_hydrogen
    optional    boolean    body    增加氢原子
  --file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --file.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --remove_ion
    optional    boolean    body    去除离子
  --remove_ligand
    optional    boolean    body    去除配体分子
  --remove_water
    optional    boolean    body    去除水分子
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth RunDrugReceptorPreprocess/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth RunDrugReceptorPreprocess/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_hydrogen": true,
    "file": {
      "add_hydrogen": true,
      "data": "raw_data",
      "format": "PDB",
      "source": "EXTRANET",
      "url": "https://files.rcsb.org/download/1TQN.pdb"
    },
    "remove_ion": true,
    "remove_ligand": true,
    "remove_water": true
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
hcloud eiHealth RunDrugReceptorPreprocess/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
"CRYST1   48.140   48.140  135.230  90.00  90.00  90.00 P 43 2 2      1\nATOM      1  N   ALA A   1      35.884  42.999  47.573  1.00 25.71           N\nATOM      2  CA  ALA A   1      36.605  42.605  46.370  1.00 25.42           C\nATOM      3  C   ALA A   1      36.452  41.114  46.099  1.00 28.64           C\nATOM      4  O   ALA A   1      36.341  40.696  44.945  1.00 29.91           O\nATOM      5  CB  ALA A   1      38.067  42.957  46.503  1.00 25.88           C\nATOM      6  N   PHE A   2      36.444  40.321  47.165  1.00 22.84           N\nATOM      7  CA  PHE A   2      36.284  38.877  47.030  1.00 24.16           C\nATOM      8  C   PHE A   2      34.841  38.439  46.851  1.00 31.28           C\nATOM      9  O   PHE A   2      34.564  37.311  46.446  1.00 33.32           O\nATOM     10  CB  PHE A   2      36.891  38.155  48.230  1.00 25.68           C\nATOM     11  CG  PHE A   2      38.356  38.400  48.371  1.00 27.21           C\n...\nATOM    978  CG1 VAL A 125      28.999  36.704  35.986  1.00 42.41           C\nATOM    979  CG2 VAL A 125      28.985  36.848  38.447  1.00 40.25           C\nATOM    980  OXT VAL A 125      30.927  33.454  36.764  1.00 62.81           O1-\nTER"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
