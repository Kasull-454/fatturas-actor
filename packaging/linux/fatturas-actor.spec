# Fattura's Actor: un'app Go (MyGO + libchiyuki), con GTK 3 aperta a runtime via purego:
# le librerie che servono sono scritte a mano qui sotto.
%global debug_package %{nil}
%global goipath github.com/egoist/mygo

Name:           fatturas-actor
Version:        0.1.0
Release:        1%{?dist}
Summary:        Turnover, AssoSoftware-style PDFs and pro forma invoices from FatturaPA XML

License:        MIT AND OFL-1.1
URL:            https://github.com/Kasull-454/fatturas-actor
Source0:        %{url}/archive/v%{version}/%{name}-%{version}.tar.gz
# i moduli Go, fatti con packaging/linux/make-vendor.sh: la build è offline
Source1:        %{url}/releases/download/v%{version}/%{name}-%{version}-vendor.tar.xz

ExclusiveArch:  x86_64 aarch64

BuildRequires:  golang >= 1.27
BuildRequires:  desktop-file-utils

# aperte con dlopen, che le dipendenze automatiche non vedono
Requires:       libgtk-3.so.0()(64bit)
Requires:       libcairo.so.2()(64bit)
Requires:       libharfbuzz.so.0()(64bit)
Requires:       libfontconfig.so.1()(64bit)
Requires:       libepoxy.so.0()(64bit)
Requires:       libEGL.so.1()(64bit)
# il menu nel Menu globale di Plasma, su Wayland (appmenu di libchiyuki)
Requires:       libwayland-client.so.0()(64bit)
Requires:       hicolor-icon-theme
Recommends:     plasma-workspace

%description
Fattura's Actor reads a folder of Italian electronic invoices (FatturaPA XML,
also signed .p7m) and shows the turnover up to today, by month and client,
with the flat-rate regime threshold. It makes PDFs laid out as the
AssoSoftware stylesheet, and pro forma invoices printed on a letterhead
(PDF or image).

Personal-use app, Italian only, written mostly by an AI model.

%prep
%autosetup -n %{name}-%{version}
tar -xJf %{SOURCE1}
# Go 1.27.x → 1.27: le patch release non cambiano il linguaggio
sed -i 's/^go 1\.27\.[0-9]*$/go 1.27/' go.mod
sed -i 's/^\(## explicit; go 1\.27\)\.[0-9]*$/\1/' vendor/modules.txt

%build
export GOFLAGS="-mod=vendor -buildvcs=false"
export GOTOOLCHAIN=local
go build -trimpath -buildmode=pie \
    -tags mygo_noinspector \
    -ldflags "-s -w -B 0x$(head -c20 /dev/urandom | od -An -tx1 | tr -d ' \n') \
      -X '%{goipath}.production=1' \
      -X '%{goipath}.packageName=fatturas-actor' \
      -X '%{goipath}.packageVersion=%{version}' \
      -X '%{goipath}.packageIdentifier=dev.moissanite.fatturasactor'" \
    -o fatturas ./cmd/fatturas

%install
install -Dpm 0755 fatturas %{buildroot}%{_bindir}/fatturas
install -Dpm 0644 assets/fatturas-actor.svg %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/%{name}.svg
install -Dpm 0644 assets/fatturas-actor-256.png %{buildroot}%{_datadir}/icons/hicolor/256x256/apps/%{name}.png
desktop-file-install --dir=%{buildroot}%{_datadir}/applications packaging/linux/%{name}.desktop

%check
desktop-file-validate %{buildroot}%{_datadir}/applications/%{name}.desktop
export GOFLAGS="-mod=vendor -buildvcs=false"
export GOTOOLCHAIN=local
go test ./internal/fattura/... ./internal/archivio/... ./internal/pdf/... ./internal/winlook/...

%files
%license LICENSE internal/pdf/fonts/LICENSE-LiberationSans
%doc README.md
%{_bindir}/fatturas
%{_datadir}/applications/%{name}.desktop
%{_datadir}/icons/hicolor/scalable/apps/%{name}.svg
%{_datadir}/icons/hicolor/256x256/apps/%{name}.png

%changelog
* Sat Dec 26 2026 Kasull-454 - 0.1.0-1
- Primo pacchetto
