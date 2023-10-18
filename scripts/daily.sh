

TOKEN=5dc2be5bbea222ab37bc926a7ecb50b6f1de0c35e38b514055c57dae1638e4d1

#curl -H "Content-Type: application/json" -H "Authorization: Bearer $TOKEN" https://api.daily.co/v1/


curl -H "Content-Type: application/json" \
     -H "Authorization: Bearer $TOKEN" \
     https://api.daily.co/v1/presence
        
