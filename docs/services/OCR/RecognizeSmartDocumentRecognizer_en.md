# RecognizeSmartDocumentRecognizer

This API detects and extracts key-value pairs, text, and table content from various document layouts, such as certificates, receipts, and forms, and converts the text into a structured format.


- Service: OCR (OCR)
- API Version: v1
- Request: `POST /v2/{{project_id}}/ocr/smart-document-recognizer`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --Enterprise-Project-Id
    optional    string    header    Enterprise project ID. OCR allows you to use Enterprise Project Management Service (EPS) to split fees for resources used by different user groups and users.
    To obtain an enterprise project ID, log in to the [Enterprise Project Management Service](https://console-intl.huaweicloud.com/eps/?region=ap-southeast-1#/projects/list), click the enterprise project name, and obtain the value of Enterprise-Project-Id on the enterprise project details page.
    For details about how to create an enterprise project, see the user guide.
    > Note:
    After an enterprise project is created, parameter transfer involves the following scenarios:
    - If a correct enterprise project ID is carried and the OCR service can be used properly, the bills will be categorized under the corresponding enterprise project.
    - If a non-existent enterprise project ID with the correct format is carried and the OCR service can be used properly, the enterprise project ID on the bills will correspond to a non-existent project.
    - If no enterprise project ID is carried or the enterprise project ID is in an incorrect format (including special characters), but the OCR service can still be used properly, the bills will be categorized under the default enterprise project.
  --character_mode
    optional    boolean    body    Whether to return single-character information. When enabled, the single-character recognition results will be returned in the "char_list" field within "ocr_result." If this parameter is not provided, single-character information will not be returned by default.
  --data
    optional    string    body    Set either this parameter or url. 
    The Base64 encoding of a single image, or PDF file must not exceed 10 MB.
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 30,000 pixels. Only images in JPEG, JPG, PNG, BMP, GIF, TIFF, WEBP, PCX, ICO, PSD, or PDF format can be recognized.
    PDFs are converted to images with a resolution of 144 dpi for document analysis, and they must meet the image size requirements mentioned above. If a PDF has multiple pages, only the first page will be recognized.
  --erase_seal
    optional    boolean    body    Whether to remove the seal that obscures text. The options are as follows:
    - true: Enables the seal erasure function.
    - false: Disables the seal erasure function.
    Setting it to true can improve the accuracy of text recognition in the areas covered by the seal.
  --form
    optional    boolean    body    Whether to recognize wired forms. A wired form displays crucial information in wired cells, like household registers and motor vehicle sales invoices. If you choose to recognize wired forms, the results will be returned with the keyword form_result.
  --formula
    optional    boolean    body    Whether to recognize formulas. The results are returned as a LaTeX sequence. If you choose to recognize formulas, the results will be returned with the keyword formula_result.
    
    - Enabling formula recognition may slow down the response speed.
    
    - Currently, formula recognition is supported for up to three lines only. Formulas exceeding three lines are not supported.
  --image_layout
    optional    boolean    body    Whether to perform secondary layout analysis on images in the document. The result will be returned in "layout_result" with the keyword "image_layout."
  --kv
    optional    boolean    body    Whether to extract key-value pairs. If you choose to extract key-value pairs, the results will be returned with the keyword kv_result.
  --kv_map
    optional    string    body    JSON-serialized string of a dictionary that needs to be passed in, which is used to normalize and map specific key values in kv_result. For example, if kv_result contains the key-value pair {"Name": "Xiaoming"}, passing in the kv_map {"Name": "Full name"} would result in {"Full Name": "Xiaoming"}.
    > NOTE:
    - "kv_map":"{"Name":"Full name"}"
  --language
    optional    string    body    Language. If this parameter is not specified, Chinese and English will be used by default. The options are: For details, see [Languages Supported by Huawei Cloud General Text OCR] (https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0042.html).
  --layout
    optional    boolean    body    Whether to analyze the layout. If you choose to analyze the layout, the results will be returned with the keyword layout_result.
  --pdf_page_number
    optional    integer    body    Specify which page of the PDF to recognize. If this parameter is specified, the content on the specified page is identified. If this parameter is not specified, the default is to recognize the first page.
  --return_excel
    optional    boolean    body    This parameter is available only when table is set to True. Whether to return the Base64-encoded field for converting a table into a Microsoft Excel file.
  --single_orientation_mode
    optional    boolean    body    Whether to enable the single direction mode. The options are as follows:
    - true: Enable the single direction mode.
    - false: Disable the single direction mode.
    
    Enabling this function when text in the image is oriented uniformly improves recognition accuracy. Disabling it when text in the image varies in direction allows for multi-direction text recognition. If not specified, true is used by default. In this case, the fields in the image are recognized as in a single direction by default.
  --table
    optional    boolean    body    Whether to recognize tables. Here, tables refer to logical tables that typically have an M x N format and have a header in the first row or column. If you choose to recognize tables, the results will be returned with the keyword table_result.
  --url
    optional    string    body    Set either this parameter or data.
    For URLs, the Base64 encoding of a single image, or PDF file must not exceed 10 MB. 
    As files will become larger after Base64 encoding, ensure proper file size checks. It is recommended that the file size not exceed 7 MB.
    No side of the image can be smaller than 15 or larger than 30,000 pixels. Only images in JPEG, JPG, PNG, BMP, GIF, TIFF, WEBP, PCX, ICO, PSD, or PDF format can be recognized.
    PDFs are converted to images with a resolution of 144 dpi for document analysis, and they must meet the image size requirements mentioned above. If a PDF has multiple pages, only the first page will be recognized.
    URL of the image or PDF file. Currently, the following URLs are supported:
    - HTTP/HTTPS URLs
    - OBS URLs. To use OBS data, authorization is required. Service, temporary, and anonymous public authorization is required. For details, see [Configuring Access Permissions of OBS](https://support.huaweicloud.com/intl/en-us/api-ocr/ocr_03_0132.html).
    > Note:
    - The API response time depends on the image download time. If the image download takes a long time, the API call will fail.
    - Ensure that the storage service where the image to be detected resides is stable and reliable. OBS is recommended for storing image data.
    - The URL cannot contain Chinese characters. If Chinese characters exist, they must be encoded using UTF-8.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud OCR RecognizeSmartDocumentRecognizer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OCR RecognizeSmartDocumentRecognizer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "character_mode": true,
    "data": "string",
    "erase_seal": true,
    "form": true,
    "formula": true,
    "image_layout": true,
    "kv": true,
    "kv_map": "string",
    "language": "string",
    "layout": true,
    "pdf_page_number": 0,
    "return_excel": true,
    "single_orientation_mode": true,
    "table": true,
    "url": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud OCR RecognizeSmartDocumentRecognizer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result.[N].ocr_result.direction
    number    Image direction
  result.[N].ocr_result.words_block_count
    integer    Number of text blocks that have been recognized
  result.[N].ocr_result.words_block_list.[N].words
    string    Text block recognition results
  result.[N].ocr_result.words_block_list.[N].location.[N].[N]
    array<integer>    List of location information about a text block
  result.[N].ocr_result.words_block_list.[N].confidence
    number    Confidence of a recognized text block
  result.[N].ocr_result.words_block_list.[N].char_list.[N].char
    string    Recognition result of a single character.
  result.[N].ocr_result.words_block_list.[N].char_list.[N].char_confidence
    number    Confidence of a single character. A higher confidence indicates a higher accuracy of the field identified. The confidence is calculated using algorithms and is not equal to the accuracy.
  result.[N].ocr_result.words_block_list.[N].char_list.[N].char_location.[N].[N]
    array<integer>    Location of a text block.
  result.[N].kv_result.kv_block_count
    integer    Number of key-value pairs recognized by the model
  result.[N].kv_result.kv_block_list.[N].key
    string    Key in a key-value pair, for example, Name in Name: Xiaoming.
  result.[N].kv_result.kv_block_list.[N].value
    string    Value in a key-value pair, for example, Xiaoming in Name: Xiaoming.
  result.[N].kv_result.kv_block_list.[N].words_block_count
    integer    Number of text boxes contained in the key-value pair
  result.[N].kv_result.kv_block_list.[N].words_block_list.[N].words
    string    Text block recognition results
  result.[N].kv_result.kv_block_list.[N].words_block_list.[N].location.[N].[N]
    array<integer>    List of location information about a text block
  result.[N].kv_result.kv_block_list.[N].words_block_list.[N].type
    string    Type
  result.[N].table_result.table_count
    integer    Number of tables recognized by the model
  result.[N].table_result.table_list.[N].location.[N].[N]
    array<integer>    Location information of the current table
  result.[N].table_result.table_list.[N].words_block_count
    integer    Number of cells in a table
  result.[N].table_result.table_list.[N].words_block_list.[N].words
    string    Character recognition results in a cell
  result.[N].table_result.table_list.[N].words_block_list.[N].rows.[N]
    array<integer>    Rows occupied by text.
  result.[N].table_result.table_list.[N].words_block_list.[N].columns.[N]
    array<integer>    Columns occupied by text.
  result.[N].table_result.table_list.[N].excel
    string    Based64 encoded string of the table recognition results. This parameter is returned only when return_excel is set to True. Decode the returned code using base64.b64decode and save it as an .xlsx file.
  result.[N].layout_result.layout_block_count
    integer    Number of document layout areas recognized by the model
  result.[N].layout_result.layout_block_list.[N].location.[N].[N]
    array<integer>    List of location information about a text block
  result.[N].layout_result.layout_block_list.[N].type
    string    Document area type, text, title, sub_title, image, image_caption, form, table, table_caption, header, footer, page_number, reference, formula, stamp, directory and footnote.
  result.[N].layout_result.layout_block_list.[N].text
    string    Text in the document area. For tables and images, the text content is not returned.
  result.[N].layout_result.layout_block_list.[N].words_ids.[N]
    array<integer>    Index list of character recognition results, indicating which text blocks in words_block_list of ocr_result are located within the document area.
  result.[N].layout_result.layout_block_list.[N].table_id
    integer    This parameter is returned only when type is table and the input parameter table is True, indicating which recognition result corresponds to the current logical table area in table_result.
  result.[N].layout_result.layout_block_list.[N].form_id
    integer    This parameter is returned only when type is form and the input parameter table is True, indicating which recognition result corresponds to the current wired form area in form_result.
  result.[N].layout_result.layout_block_list.[N].formula_id
    integer    This parameter is returned only when type is formula and the input parameter formula is True, indicating which recognition result corresponds to the current wired form area in formula_result.
  result.[N].form_result.form_count
    integer    Number of wired forms recognized by the model
  result.[N].form_result.form_list.[N].location.[N].[N]
    array<integer>    Location information of the current table
  result.[N].form_result.form_list.[N].words_block_count
    integer    Number of cells in a table
  result.[N].form_result.form_list.[N].words_block_list.[N].words
    string    Character recognition results in a cell
  result.[N].form_result.form_list.[N].words_block_list.[N].rows.[N]
    array<integer>    Rows occupied by text.
  result.[N].form_result.form_list.[N].words_block_list.[N].columns.[N]
    array<integer>    Columns occupied by text.
  result.[N].form_result.form_list.[N].excel
    string    Based64 encoded string of the table recognition results. This parameter is returned only when return_excel is set to True. Decode the returned code using base64.b64decode and save it as an .xlsx file.
  result.[N].formula_result.formula_count
    integer    Number of mathematical formulas identified by the model.
  result.[N].formula_result.formula_list.[N].formula
    string    Mathematical formula recognition result, which is a latex character string.
  result.[N].formula_result.formula_list.[N].location.[N].[N]
    array<integer>    Mathematical formula location information
  result.[N].formula_result.formula_list.[N].type
    string    Formula category, values include formula, embedded_formula.
    formula: Independent formula
    embedded_formula: Inline formula
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "formula_result": {
        "formula_count": 1,
        "formula_list": [
          {
            "formula": "\\\\int _ { L } \\\\left ( 2 x y ^ { 3 } - y ^ { 2 } \\\\cos x \\\\right ) \\\\mathrm { d } x + \\\\left ( 1 - 2 y \\\\sin x + 3 x ^ { 2 } y ^ { 2 } \\\\right ) \\\\mathrm { d } y",
            "location": [
              [
                171,
                919
              ],
              [
                950,
                919
              ],
              [
                950,
                967
              ],
              [
                171,
                967
              ]
            ]
          }
        ]
      }
    },
    {
      "layout_result": {
        "layout_block_count": 19,
        "layout_block_list": [
          {
            "location": [
              [
                1165,
                368
              ],
              [
                2031,
                368
              ],
              [
                2031,
                465
              ],
              [
                1165,
                465
              ]
            ],
            "text": "Heilongjiang VAT Special Invoice",
            "type": "title",
            "words_ids": [
              0
            ]
          },
          {
            "form_id": 0,
            "location": [
              [
                15,
                19
              ],
              [
                1078,
                19
              ],
              [
                1078,
                637
              ],
              [
                15,
                637
              ]
            ],
            "text": "xxxx",
            "type": "form",
            "words_ids": [
              2,
              3,
              4
            ]
          },
          {
            "location": [
              [
                18,
                180
              ],
              [
                1077,
                180
              ],
              [
                1077,
                636
              ],
              [
                18,
                636
              ]
            ],
            "table_id": 0,
            "text": "xxxx",
            "type": "table",
            "words_ids": [
              0,
              1,
              2
            ]
          }
        ]
      }
    },
    {
      "form_result": {
        "form_count": 1,
        "form_list": [
          {
            "excel": "UEsDBBQAAAAIAAAAIQBhXUk6TwEAAI8EAAATAAAAW0NvbnRlbnRfVHlwZX...",
            "location": [
              [
                15,
                19
              ],
              [
                1074,
                19
              ],
              [
                1074,
                636
              ],
              [
                15,
                636
              ]
            ],
            "words_block_count": 24,
            "words_block_list": [
              {
                "columns": [
                  0,
                  1,
                  2
                ],
                "rows": [
                  0
                ],
                "words": "xxx"
              },
              {
                "columns": [
                  0,
                  1,
                  2
                ],
                "rows": [
                  1
                ],
                "words": "xxxx"
              }
            ]
          }
        ]
      }
    },
    {
      "table_result": {
        "table_count": 1,
        "table_list": [
          {
            "excel": "xxxx",
            "location": [
              [
                275,
                967
              ],
              [
                2919,
                967
              ],
              [
                2919,
                1177
              ],
              [
                275,
                1177
              ]
            ],
            "words_block_count": 24,
            "words_block_list": [
              {
                "columns": [
                  0
                ],
                "rows": [
                  0
                ],
                "words": "Name of goods or taxable labor services"
              },
              {
                "columns": [
                  1
                ],
                "rows": [
                  0
                ],
                "words": "Specifications and model"
              }
            ]
          }
        ]
      }
    },
    {
      "kv_result": {
        "kv_block_count": 25,
        "kv_block_list": [
          {
            "key": "Invoice issuance date",
            "value": "August 31, 2017",
            "words_block_count": 2,
            "words_block_list": [
              {
                "location": [
                  [
                    2241,
                    589
                  ],
                  [
                    2480,
                    592
                  ],
                  [
                    2480,
                    646
                  ],
                  [
                    2241,
                    643
                  ]
                ],
                "type": "key",
                "words": "Invoice issuance date"
              },
              {
                "location": [
                  [
                    2479,
                    591
                  ],
                  [
                    2850,
                    595
                  ],
                  [
                    2850,
                    649
                  ],
                  [
                    2479,
                    645
                  ]
                ],
                "type": "value",
                "words": "Invoice issuance date"
              }
            ]
          }
        ]
      }
    },
    {
      "ocr_result": {
        "direction": 0.4767,
        "words_block_count": 67,
        "words_block_list": [
          {
            "confidence": 0.9552,
            "location": [
              [
                430,
                100
              ],
              [
                874,
                99
              ],
              [
                874,
                139
              ],
              [
                430,
                141
              ]
            ],
            "words": "Heilongjiang VAT Special Invoice"
          }
        ]
      }
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "AIS.0103",
  "error_msg": "The image size does not meet the requirements."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
