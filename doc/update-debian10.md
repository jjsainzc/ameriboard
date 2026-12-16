# Update en debian 10

```
curl -fsSL https://raw.githubusercontent.com/jjsainzc/repo-deb/main/hc1lnm.gpg \
  | gpg --dearmor --yes -o /usr/share/keyrings/hc1lnm-archive-keyring.gpg && \
rm -f /etc/apt/sources.list.d/mi-repo.list && \
sed -i 's|^deb .*jjsainzc\.github\.io/repo-deb|# &|' /etc/apt/sources.list && \
grep -rn "jjsainzc\.github\.io/repo-deb" /etc/apt/sources.list.d/ 2>/dev/null | cut -d: -f1 | sort -u | xargs -r sed -i 's|^deb .*jjsainzc\.github\.io/repo-deb|# &|' && \
echo "deb [signed-by=/usr/share/keyrings/hc1lnm-archive-keyring.gpg arch=$(dpkg --print-architecture)] https://jjsainzc.github.io/repo-deb/ ./" \
  | tee /etc/apt/sources.list.d/amerinet.list && \
apt-get update -o Dir::Etc::sourcelist="/etc/apt/sources.list.d/amerinet.list" -o Dir::Etc::sourceparts="-" -o APT::Get::List-Cleanup="0" && \
apt-get install --only-upgrade -y ameriboard
```
